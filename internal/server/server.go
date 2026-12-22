// Package server is the Wi-Fi control surface that runs on the Kindle.
// Muse, Claude Code hooks, a phone browser, or any HTTP client on the
// LAN can POST a face state; the server renders it and pushes it to the
// e-ink panel through FBInk or eips. There is deliberately no endpoint
// that executes arbitrary shell commands.
package server

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tamago797/kindle6-agent-face/internal/face"
)

const Version = "1.5.1"

// Config is populated from AGENTFACE_* environment variables (set by
// start.sh from agentface.conf) so the same binary works on every model.
type Config struct {
	Addr          string // listen address, default ":8765"
	Token         string // bearer token; empty = no auth (LAN only, warned)
	Width, Height int    // panel pixels; 0 = auto-detect
	Display       string // auto | fbink | eips | none
	FBInkPath     string
	EipsPath      string
	AnimateEvery  time.Duration // 0 disables blink/dot animation
	Hello         string        // first-screen message (IP / token hint)
	RestoreCmd    string        // run on /exit, e.g. restart framework
	TmpDir        string
	CommandFile   string        // USB command file to poll; "" disables
	CommandPoll   time.Duration // USB command poll interval, default 2s
	TapExitCount  int           // taps to exit; 0 disables, default 5
	TapExitWindow time.Duration // tap gesture window, default 3s
	WeatherLat    float64       // forecast location; WeatherOff disables
	WeatherLon    float64
	WeatherOff    bool
	FullEvery     int // force full refresh every N updates (ghosting); 0 = only when asked
}

func ConfigFromEnv() Config {
	c := Config{
		Addr:         envOr("AGENTFACE_ADDR", ":8765"),
		Token:        os.Getenv("AGENTFACE_TOKEN"),
		Display:      strings.ToLower(envOr("AGENTFACE_DISPLAY", "auto")),
		FBInkPath:    os.Getenv("AGENTFACE_FBINK"),
		EipsPath:     os.Getenv("AGENTFACE_EIPS"),
		Hello:        os.Getenv("AGENTFACE_HELLO"),
		RestoreCmd:   os.Getenv("AGENTFACE_RESTORE_CMD"),
		TmpDir:       envOr("AGENTFACE_TMPDIR", os.TempDir()),
		AnimateEvery: 6 * time.Second,
		CommandFile:  envOr("AGENTFACE_COMMAND_FILE", "/mnt/us/extensions/agentface/command.json"),
		CommandPoll:   2 * time.Second,
		TapExitCount:  5,
		TapExitWindow: 3 * time.Second,
		WeatherLat:    22.62, // Kaohsiung
		WeatherLon:    120.31,
		WeatherOff:    os.Getenv("AGENTFACE_WEATHER") == "0",
		FullEvery:     5,
	}
	if v := os.Getenv("AGENTFACE_FULL_REFRESH_EVERY"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.FullEvery = n
		}
	}
	if v := os.Getenv("AGENTFACE_WEATHER_LAT"); v != "" {
		c.WeatherLat, _ = strconv.ParseFloat(v, 64)
	}
	if v := os.Getenv("AGENTFACE_WEATHER_LON"); v != "" {
		c.WeatherLon, _ = strconv.ParseFloat(v, 64)
	}
	if v := os.Getenv("AGENTFACE_TAP_EXIT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.TapExitCount = n
		}
	}
	if v := os.Getenv("AGENTFACE_COMMAND_POLL_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			c.CommandPoll = time.Duration(n) * time.Second
		}
	}
	c.Width, _ = strconv.Atoi(os.Getenv("AGENTFACE_WIDTH"))
	c.Height, _ = strconv.Atoi(os.Getenv("AGENTFACE_HEIGHT"))
	if v := os.Getenv("AGENTFACE_ANIMATE_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.AnimateEvery = time.Duration(n) * time.Second
		}
	}
	if c.Width <= 0 || c.Height <= 0 {
		c.Width, c.Height = DetectPanelSize()
	}
	return c
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// DetectPanelSize reads the framebuffer size and normalizes to portrait.
// Known panels: PW6 1264x1680, KT6 1072x1448, PW2 (6th gen) 758x1024.
func DetectPanelSize() (int, int) {
	for _, p := range []string{"/sys/class/graphics/fb0/virtual_size", "/sys/class/graphics/fb0/modes"} {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		s := strings.TrimSpace(string(b))
		s = strings.TrimPrefix(s, "U:")
		s = strings.Split(s, "p")[0]
		parts := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == 'x' })
		if len(parts) >= 2 {
			w, e1 := strconv.Atoi(strings.TrimSpace(parts[0]))
			h, e2 := strconv.Atoi(strings.TrimSpace(parts[1]))
			if e1 == nil && e2 == nil && w >= 200 && h >= 200 {
				if w > h { // framebuffer is often landscape-native
					w, h = h, w
				}
				return w, h
			}
		}
	}
	return 1264, 1680 // Paperwhite 6 default; override in agentface.conf
}

type state struct {
	Agent   string    `json:"agent"`
	State   string    `json:"state"`
	Message string    `json:"message"`
	Updated time.Time `json:"updated_at"`
}

type Server struct {
	cfg     Config
	started time.Time

	mu        sync.Mutex // guards st, frame, display calls
	st        state
	frame     int
	weather   []string
	rotation  int // 0/90/180/270 clockwise, swipe-right gesture
	updates   int // display updates since start, for full-refresh cadence
	lastPNG   []byte
	displayer string // resolved: fbink | eips | none
	fbink     string
	eips      string

	httpSrv *http.Server
	done    chan struct{}
}

func New(cfg Config) *Server {
	s := &Server{
		cfg:     cfg,
		started: time.Now(),
		st:      state{Agent: face.AgentMuse, State: "idle", Message: cfg.Hello, Updated: time.Now()},
		done:    make(chan struct{}),
	}
	s.fbink = firstExisting(cfg.FBInkPath,
		"/mnt/us/libkh/bin/fbink", "/mnt/us/usbnet/bin/fbink",
		"/usr/bin/fbink", "/usr/sbin/fbink", "fbink")
	s.eips = firstExisting(cfg.EipsPath, "/usr/sbin/eips", "/usr/bin/eips", "eips")
	switch cfg.Display {
	case "none":
		s.displayer = "none"
	case "fbink":
		s.displayer = "fbink"
	case "eips":
		s.displayer = "eips"
	default: // auto
		if s.fbink != "" {
			s.displayer = "fbink"
		} else if s.eips != "" {
			s.displayer = "eips"
		} else {
			s.displayer = "none"
		}
	}
	return s
}

func firstExisting(explicit string, candidates ...string) string {
	if explicit != "" {
		return explicit
	}
	for _, c := range candidates {
		if strings.Contains(c, "/") {
			if _, err := os.Stat(c); err == nil {
				return c
			}
		} else if p, err := exec.LookPath(c); err == nil {
			return p
		}
	}
	return ""
}

// Handler builds the HTTP routes (exported for tests).
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /", s.handlePanel)
	mux.HandleFunc("GET /state", s.auth(s.handleState))
	mux.HandleFunc("GET /preview.png", s.auth(s.handlePreview))
	mux.HandleFunc("POST /face", s.auth(s.handleFace))
	mux.HandleFunc("POST /text", s.auth(s.handleText))
	mux.HandleFunc("POST /image", s.auth(s.handleImage))
	mux.HandleFunc("POST /brightness", s.auth(s.handleBrightness))
	mux.HandleFunc("POST /exit", s.auth(s.handleExit))
	return mux
}

// Run serves until /exit or a listen error. It paints the hello face first.
func (s *Server) Run() error {
	if s.cfg.Token == "" {
		log.Printf("WARNING: AGENTFACE_TOKEN is empty; anyone on the Wi-Fi LAN can control this Kindle face")
	}
	log.Printf("agentface %s listening on %s panel=%dx%d display=%s fbink=%q eips=%q",
		Version, s.cfg.Addr, s.cfg.Width, s.cfg.Height, s.displayer, s.fbink, s.eips)
	s.paint(true)
	if s.cfg.AnimateEvery > 0 {
		go s.animateLoop()
	}
	if s.cfg.CommandFile != "" {
		log.Printf("usb command file: %s (poll %s)", s.cfg.CommandFile, s.cfg.CommandPoll)
		go s.commandLoop()
	}
	if s.cfg.TapExitCount > 0 {
		go s.touchLoop()
	}
	if !s.cfg.WeatherOff {
		go s.weatherLoop()
	}
	s.httpSrv = &http.Server{
		Addr:              s.cfg.Addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	err := s.httpSrv.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

func (s *Server) animateLoop() {
	t := time.NewTicker(s.cfg.AnimateEvery)
	defer t.Stop()
	for {
		select {
		case <-s.done:
			return
		case <-t.C:
			s.mu.Lock()
			animated := s.st.State == "thinking" || s.st.State == "working" ||
				s.st.State == "waiting" || s.st.State == "idle"
			s.mu.Unlock()
			if animated {
				s.mu.Lock()
				s.frame++
				s.mu.Unlock()
				s.paint(false) // show() forces full refresh every FullEvery updates
			}
		}
	}
}

// paint renders the current state and pushes it to the panel.
func (s *Server) paint(full bool) error {
	s.mu.Lock()
	w, h := s.cfg.Width, s.cfg.Height
	if s.rotation == 90 || s.rotation == 270 {
		w, h = h, w // render landscape, rotate into the portrait panel
	}
	img := face.Render(face.Options{
		Width: w, Height: h,
		Agent: s.st.Agent, State: s.st.State, Message: s.st.Message, Frame: s.frame,
		Weather: s.weather,
	})
	img = rotateGray(img, s.rotation)
	s.mu.Unlock()
	return s.show(img, full)
}

func (s *Server) show(img image.Image, full bool) error {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return err
	}
	s.mu.Lock()
	s.lastPNG = buf.Bytes()
	s.updates++
	if s.cfg.FullEvery > 0 && s.updates%s.cfg.FullEvery == 0 {
		full = true // periodic full refresh clears e-ink ghosting
	}
	s.mu.Unlock()
	if s.displayer == "none" {
		return nil
	}
	path := filepath.Join(s.cfg.TmpDir, "agentface-current.png")
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		return err
	}
	var cmd *exec.Cmd
	switch s.displayer {
	case "fbink":
		wave := "GL16"
		args := []string{"-q"}
		if full {
			wave = "GC16"
			args = append(args, "-c")
		}
		args = append(args, "-W", wave, "-g", "file="+path)
		cmd = exec.Command(s.fbink, args...)
	case "eips":
		args := []string{}
		if full {
			args = append(args, "-f")
		}
		args = append(args, "-g", path)
		cmd = exec.Command(s.eips, args...)
	default:
		return nil
	}
	out, err := runWithTimeout(cmd, 20*time.Second)
	if err != nil {
		log.Printf("display via %s failed: %v (%s)", s.displayer, err, strings.TrimSpace(out))
		return fmt.Errorf("display: %w", err)
	}
	return nil
}

func runWithTimeout(cmd *exec.Cmd, d time.Duration) (string, error) {
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Start(); err != nil {
		return "", err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return buf.String(), err
	case <-time.After(d):
		_ = cmd.Process.Kill()
		return buf.String(), fmt.Errorf("timed out after %s", d)
	}
}

// --- handlers -------------------------------------------------------------

func (s *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.Token != "" {
			got := r.Header.Get("X-AgentFace-Token")
			if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
				got = strings.TrimPrefix(h, "Bearer ")
			}
			if subtle.ConstantTimeCompare([]byte(got), []byte(s.cfg.Token)) != 1 {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "bad or missing token"})
				return
			}
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) snapshot() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return map[string]any{
		"ok": true, "version": Version,
		"agent": s.st.Agent, "state": s.st.State, "message": s.st.Message,
		"updated_at": s.st.Updated.Format(time.RFC3339),
		"width":      s.cfg.Width, "height": s.cfg.Height, "display": s.displayer,
		"uptime_seconds": int(time.Since(s.started).Seconds()),
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "version": Version, "service": "kindle-agent-face"})
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.snapshot())
}

func (s *Server) handlePreview(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	pngBytes := s.lastPNG
	st, frame := s.st, s.frame
	s.mu.Unlock()
	if pngBytes == nil {
		img := face.Render(face.Options{Width: s.cfg.Width, Height: s.cfg.Height,
			Agent: st.Agent, State: st.State, Message: st.Message, Frame: frame})
		var buf bytes.Buffer
		_ = png.Encode(&buf, img)
		pngBytes = buf.Bytes()
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(pngBytes)
}

type faceRequest struct {
	Agent   string `json:"agent"`
	State   string `json:"state"`
	Message string `json:"message"`
}

func (s *Server) handleFace(w http.ResponseWriter, r *http.Request) {
	var req faceRequest
	// Accept JSON body, or form/query params for simple curl use.
	if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON: " + err.Error()})
			return
		}
	} else {
		_ = r.ParseForm()
		req = faceRequest{Agent: r.Form.Get("agent"), State: r.Form.Get("state"), Message: r.Form.Get("message")}
	}
	agent, ok := face.NormalizeAgent(req.Agent)
	if req.Agent == "" {
		s.mu.Lock()
		agent, ok = s.st.Agent, true
		s.mu.Unlock()
	}
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "agent must be muse or claude-code"})
		return
	}
	st, ok := face.NormalizeState(req.State)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false,
			"error": "state must be one of " + strings.Join(face.States, ", ")})
		return
	}
	msg := req.Message
	if len([]rune(msg)) > 140 {
		msg = string([]rune(msg)[:140])
	}
	s.mu.Lock()
	s.st = state{Agent: agent, State: st, Message: msg, Updated: time.Now()}
	s.frame = 0
	s.mu.Unlock()
	resp := s.snapshot()
	if err := s.paint(true); err != nil {
		resp["display_warning"] = err.Error()
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleText(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON"})
		return
	}
	img := face.RenderText(s.cfg.Width, s.cfg.Height, req.Title, req.Body)
	resp := s.snapshot()
	if err := s.show(img, true); err != nil {
		resp["display_warning"] = err.Error()
	}
	writeJSON(w, http.StatusOK, resp)
}

// handleImage displays a caller-rendered PNG (the way to show CJK text:
// render it on the computer, send the picture).
func (s *Server) handleImage(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 16<<20))
	if err != nil || len(body) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "empty body; POST a PNG"})
		return
	}
	src, err := png.Decode(bytes.NewReader(body))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "not a PNG: " + err.Error()})
		return
	}
	img := fitToPanel(src, s.cfg.Width, s.cfg.Height)
	resp := s.snapshot()
	if err := s.show(img, true); err != nil {
		resp["display_warning"] = err.Error()
	}
	writeJSON(w, http.StatusOK, resp)
}

// fitToPanel nearest-neighbour scales src to fit the panel on white.
func fitToPanel(src image.Image, w, h int) *image.Gray {
	out := image.NewGray(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out.SetGray(x, y, face.White)
		}
	}
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw == 0 || sh == 0 {
		return out
	}
	scale := float64(w) / float64(sw)
	if s2 := float64(h) / float64(sh); s2 < scale {
		scale = s2
	}
	dw, dh := int(float64(sw)*scale), int(float64(sh)*scale)
	ox, oy := (w-dw)/2, (h-dh)/2
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			c := color.GrayModel.Convert(src.At(sb.Min.X+int(float64(x)/scale), sb.Min.Y+int(float64(y)/scale))).(color.Gray)
			out.SetGray(ox+x, oy+y, c)
		}
	}
	return out
}

func (s *Server) handleBrightness(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Level int `json:"level"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil || req.Level < 0 || req.Level > 24 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "level must be 0-24"})
		return
	}
	// Front-light intensity via Kindle's lipc property service (best effort:
	// property names are stable across PW2..PW6 firmware).
	cmd := exec.Command("lipc-set-prop", "com.lab126.powerd", "flIntensity", strconv.Itoa(req.Level))
	out, err := runWithTimeout(cmd, 5*time.Second)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": "lipc-set-prop failed: " + strings.TrimSpace(out)})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "level": req.Level})
}

func (s *Server) handleExit(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "bye": true})
	go s.shutdown("http /exit")
}

// shutdown stops the daemon and restores the Kindle UI (shared by
// POST /exit and the tap-to-exit gesture).
func (s *Server) shutdown(reason string) {
	log.Printf("shutting down: %s", reason)
	func() {
		time.Sleep(300 * time.Millisecond)
		close(s.done)
		if s.cfg.RestoreCmd != "" {
			log.Printf("running restore command: %s", s.cfg.RestoreCmd)
			_, _ = runWithTimeout(exec.Command("/bin/sh", "-c", s.cfg.RestoreCmd), 30*time.Second)
		}
		if s.httpSrv != nil {
			_ = s.httpSrv.Close()
		}
		// If Run() was never used (tests), still unblock main via done.
		os.Exit(0)
	}()
}

// LocalIP returns the first non-loopback IPv4 address (for the hello face).
func LocalIP() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok {
				if ip4 := ipnet.IP.To4(); ip4 != nil {
					return ip4.String()
				}
			}
		}
	}
	return ""
}
