package server

// USB control: when a 7th-generation Kindle (KT2/PW3/Voyage) is plugged
// into a computer it appears as a USB mass-storage drive. A computer can
// drop a command file into extensions/agentface/command.json on that
// drive; the daemon polls for it, applies the face, deletes the file and
// writes command-result.json next to it. No Wi-Fi needed. Note the face
// usually changes right after the drive is ejected/unmounted, because
// while USB storage is mounted the Kindle shows the USB screen and the
// vfat cache may hide host writes until eject.
//
// Command file formats:
//   JSON:  {"agent":"muse","state":"working","message":"via usb"}
//          {"title":"HELLO","body":"text screen"}
//   Plain: muse working via usb      (agent state message...)

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tamago797/kindle6-agent-face/internal/face"
)

type usbCommand struct {
	Agent   string `json:"agent"`
	State   string `json:"state"`
	Message string `json:"message"`
	Title   string `json:"title"`
	Body    string `json:"body"`
}

func parseUSBCommand(data []byte) (usbCommand, bool) {
	s := strings.TrimSpace(string(data))
	if s == "" {
		return usbCommand{}, false
	}
	if strings.HasPrefix(s, "{") {
		var cmd usbCommand
		if err := json.Unmarshal([]byte(s), &cmd); err != nil {
			return usbCommand{}, false
		}
		return cmd, true
	}
	parts := strings.Fields(s)
	if len(parts) < 2 {
		return usbCommand{}, false
	}
	return usbCommand{Agent: parts[0], State: parts[1], Message: strings.Join(parts[2:], " ")}, true
}

// applyUSBCommand applies one parsed command; returns an error string or "".
func (s *Server) applyUSBCommand(cmd usbCommand) string {
	if cmd.Title != "" || cmd.Body != "" {
		img := face.RenderText(s.cfg.Width, s.cfg.Height, cmd.Title, cmd.Body)
		if err := s.show(img, true); err != nil {
			return err.Error()
		}
		return ""
	}
	agent, ok := face.NormalizeAgent(cmd.Agent)
	if cmd.Agent == "" {
		s.mu.Lock()
		agent, ok = s.st.Agent, true
		s.mu.Unlock()
	}
	if !ok {
		return "agent must be muse or claude-code"
	}
	st, ok := face.NormalizeState(cmd.State)
	if !ok {
		return "state must be one of " + strings.Join(face.States, ", ")
	}
	msg := cmd.Message
	if len([]rune(msg)) > 140 {
		msg = string([]rune(msg)[:140])
	}
	s.mu.Lock()
	s.st = state{Agent: agent, State: st, Message: msg, Updated: time.Now()}
	s.frame = 0
	s.mu.Unlock()
	if err := s.paint(true); err != nil {
		return err.Error()
	}
	return ""
}

// checkCommandFile processes the USB command file once if present.
func (s *Server) checkCommandFile() {
	path := s.cfg.CommandFile
	if path == "" {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return // not present (normal) or unreadable while USB-mounted
	}
	cmd, ok := parseUSBCommand(data)
	result := map[string]any{"ok": ok, "via": "usb", "at": time.Now().Format(time.RFC3339)}
	if ok {
		if errStr := s.applyUSBCommand(cmd); errStr != "" {
			result["ok"] = false
			result["error"] = errStr
		}
	} else {
		result["error"] = "unparsable command file"
	}
	log.Printf("usb command: %+v -> %v", cmd, result["ok"])
	// Remove first so a failed result write cannot re-trigger the command.
	_ = os.Remove(path)
	if b, err := json.Marshal(result); err == nil {
		_ = os.WriteFile(filepath.Join(filepath.Dir(path), "command-result.json"), b, 0o644)
	}
}

func (s *Server) commandLoop() {
	every := s.cfg.CommandPoll
	if every <= 0 {
		every = 2 * time.Second
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-s.done:
			return
		case <-t.C:
			s.checkCommandFile()
		}
	}
}
