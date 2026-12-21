// Package face renders grayscale agent expressions sized for Kindle
// e-ink panels (Paperwhite 6: 1264x1680, Paperwhite 2 / 6th gen: 758x1024,
// basic Kindle 2024: 1072x1448, or any other size). Everything is drawn
// with plain geometry so a static binary needs no font files or assets.
package face

import (
	"image"
	"image/color"
	"math"
	"strings"
)

var (
	White = color.Gray{Y: 255}
	Black = color.Gray{Y: 0}
	Gray  = color.Gray{Y: 150}
	Light = color.Gray{Y: 215}
)

// Agents and states understood by the renderer (and the HTTP API).
const (
	AgentMuse       = "muse"
	AgentClaudeCode = "claude-code"
)

var States = []string{"idle", "thinking", "working", "waiting", "done", "error", "sleep"}

// NormalizeAgent maps aliases to a canonical agent id.
func NormalizeAgent(a string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(a)) {
	case "muse":
		return AgentMuse, true
	case "claude", "claude-code", "claudecode", "claude_code", "cc":
		return AgentClaudeCode, true
	}
	return "", false
}

// NormalizeState maps aliases to a canonical state.
func NormalizeState(s string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "idle", "ready":
		return "idle", true
	case "thinking", "think", "planning":
		return "thinking", true
	case "working", "work", "tool", "running", "busy", "coding":
		return "working", true
	case "waiting", "wait", "blocked", "ask", "input":
		return "waiting", true
	case "done", "success", "ok", "complete", "completed", "finished":
		return "done", true
	case "error", "fail", "failed", "failure":
		return "error", true
	case "sleep", "sleeping", "off", "bye":
		return "sleep", true
	}
	return "", false
}

func AgentLabel(agent string) string {
	if agent == AgentClaudeCode {
		return "CLAUDE CODE"
	}
	return "MUSE"
}

// Options describes one frame.
type Options struct {
	Width, Height int
	Agent         string
	State         string
	Message       string
	Frame         int      // animation frame counter (blink / dots)
	Weather       []string // footer lines, e.g. today/tomorrow forecast
}

// Render draws one full-screen face frame.
func Render(o Options) *image.Gray {
	w, h := o.Width, o.Height
	if w < 200 {
		w = 758
	}
	if h < 200 {
		h = 1024
	}
	img := image.NewGray(image.Rect(0, 0, w, h))
	fillRect(img, 0, 0, w, h, White)

	u := float64(minInt(w, h)) / 100.0 // design unit; min dimension so landscape keeps proportions
	thick := maxInt(3, int(u*1.1))

	// Frame border.
	inset := int(u * 3)
	rectOutline(img, inset, inset, w-2*inset, h-2*inset, maxInt(2, thick/2), Black)

	// Header: agent label + identity badge.
	labelScale := maxInt(2, int(u*0.85))
	DrawTextCentered(img, w/2, int(u*7), labelScale, AgentLabel(o.Agent), Black)
	if o.Agent == AgentClaudeCode {
		badgeScale := maxInt(2, int(u*0.8))
		DrawTextCentered(img, w/2, int(u*7)+9*labelScale, badgeScale, "</>", Black)
	} else {
		sparkle(img, w/2, int(u*7)+9*labelScale+int(u*3), u*3.2, Black)
	}

	// Face geometry.
	cx := float64(w) / 2
	eyeY := float64(h) * 0.40
	eyeDX := u * 17
	eyeR := u * 5.2
	mouthY := float64(h) * 0.565

	blink := o.Frame%4 == 3 && (o.State == "idle" || o.State == "thinking" || o.State == "working" || o.State == "waiting")

	switch o.State {
	case "thinking":
		brow(img, cx-eyeDX, eyeY-eyeR*2.0, u*7.5, u*0.8, thick)
		brow(img, cx+eyeDX, eyeY-eyeR*2.7, u*7.5, -u*0.8, thick) // one brow raised
		eye(img, cx-eyeDX, eyeY, eyeR, u*2.2, -u*1.8, blink)
		eye(img, cx+eyeDX, eyeY, eyeR, u*2.2, -u*1.8, blink)
		circleOutline(img, cx, mouthY, u*2.6, thick, Black) // small "o"
		// Thought bubbles trailing up-right, ending in a "?".
		circleOutline(img, cx+eyeDX+u*8, eyeY-u*17, u*1.8, thick, Black)
		circleOutline(img, cx+eyeDX+u*13.5, eyeY-u*24, u*4.6, thick, Black)
		qScale := maxInt(2, int(u*0.95))
		DrawTextCentered(img, int(cx+eyeDX+u*13.5), int(eyeY-u*24)-7*qScale/2, qScale, "?", Black)
	case "working":
		brow(img, cx-eyeDX, eyeY-eyeR*2.0, u*8.5, -u*2.0, thick) // inner ends down: focus
		brow(img, cx+eyeDX, eyeY-eyeR*2.0, u*8.5, u*2.0, thick)
		eye(img, cx-eyeDX, eyeY, eyeR, 0, u*0.8, blink)
		eye(img, cx+eyeDX, eyeY, eyeR, 0, u*0.8, blink)
		arc(img, cx, mouthY-u*2, u*7, 25, 155, thick, Black) // determined slight smile
		// Animated progress dots.
		dots := o.Frame%4 + 1
		for i := 0; i < 4; i++ {
			c := Light
			if i < dots {
				c = Black
			}
			disc(img, cx+float64(i-1)*u*7-u*3.5, float64(h)*0.665, u*1.9, c)
		}
	case "waiting":
		brow(img, cx-eyeDX, eyeY-eyeR*2.3, u*8, -u*0.8, thick)
		brow(img, cx+eyeDX, eyeY-eyeR*2.3, u*8, u*0.8, thick)
		eye(img, cx-eyeDX, eyeY, eyeR, u*2.4, 0, blink) // glancing at the clock
		eye(img, cx+eyeDX, eyeY, eyeR, u*2.4, 0, blink)
		line(img, cx-u*6, mouthY, cx+u*6, mouthY, thick, Black)
		clock(img, cx+eyeDX+u*13.5, eyeY-u*20, u*6.5, thick)
	case "done":
		happyEye(img, cx-eyeDX, eyeY, u*7.5, thick)
		happyEye(img, cx+eyeDX, eyeY, u*7.5, thick)
		arc(img, cx, mouthY-u*4, u*11, 15, 165, thick+2, Black) // big smile
		blush(img, cx-eyeDX-u*9, mouthY-u*3, u)
		blush(img, cx+eyeDX+u*9, mouthY-u*3, u)
		checkBadge(img, cx+eyeDX+u*13, eyeY-u*17, u*7, thick)
	case "error":
		xEye(img, cx-eyeDX, eyeY, u*5.5, thick+1)
		xEye(img, cx+eyeDX, eyeY, u*5.5, thick+1)
		// Wavy mouth.
		px, py := cx-u*9, mouthY
		for i := 1; i <= 24; i++ {
			x := cx - u*9 + float64(i)*(u*18/24)
			y := mouthY + math.Sin(float64(i)/24*math.Pi*3)*u*1.6
			line(img, px, py, x, y, thick, Black)
			px, py = x, y
		}
		bangBadge(img, cx+eyeDX+u*13, eyeY-u*17, u*7, thick)
	case "sleep":
		closedEye(img, cx-eyeDX, eyeY, u*7.5, thick)
		closedEye(img, cx+eyeDX, eyeY, u*7.5, thick)
		circleOutline(img, cx, mouthY, u*2.2, thick, Black)
		zScale := maxInt(2, int(u*0.9))
		DrawText(img, int(cx+eyeDX+u*6), int(eyeY-u*15), zScale, "Z", Black)
		DrawText(img, int(cx+eyeDX+u*11), int(eyeY-u*22), zScale+1, "Z", Black)
		DrawText(img, int(cx+eyeDX+u*17), int(eyeY-u*30), zScale+2, "Z", Black)
	default: // idle
		eye(img, cx-eyeDX, eyeY, eyeR, 0, 0, blink)
		eye(img, cx+eyeDX, eyeY, eyeR, 0, 0, blink)
		arc(img, cx, mouthY-u*3, u*8.5, 20, 160, thick, Black)
		blush(img, cx-eyeDX-u*9, mouthY-u*3, u)
		blush(img, cx+eyeDX+u*9, mouthY-u*3, u)
	}

	// Bottom stack, anchored to the bottom edge so portrait and
	// landscape (rotated) both fit: pill, message, weather footer.
	stateScale := maxInt(2, int(u*0.75))
	stateText := strings.ToUpper(o.State)
	pillW := TextWidth(stateText, stateScale) + int(u*8)
	pillH := 7*stateScale + int(u*4)

	msgScale := maxInt(2, int(u*0.62))
	var msgLines []string
	if msg := strings.TrimSpace(o.Message); msg != "" {
		maxChars := (w - int(u*14)) / (6 * msgScale)
		maxLines := 3
		if len(o.Weather) > 0 {
			maxLines = 2
		}
		msgLines = WrapText(msg, maxChars, maxLines)
	}

	wScale := maxInt(2, int(u*0.58))
	bottom := h - inset - int(u*2)
	weatherY := bottom - len(o.Weather)*10*wScale
	sepY := weatherY - int(u*2)
	cursor := sepY
	if len(o.Weather) == 0 {
		cursor = bottom
	}
	msgY := cursor - len(msgLines)*10*msgScale
	if len(msgLines) > 0 {
		cursor = msgY - int(u*2)
	}
	pillY := cursor - pillH
	pillX := (w - pillW) / 2
	roundedRectOutline(img, pillX, pillY, pillW, pillH, pillH/2, maxInt(2, thick/2), Black)
	DrawTextCentered(img, w/2, pillY+(pillH-7*stateScale)/2, stateScale, stateText, Black)

	for i, ln := range msgLines {
		DrawTextCentered(img, w/2, msgY+i*10*msgScale, msgScale, ln, Black)
	}

	if len(o.Weather) > 0 {
		line(img, float64(inset)+u*4, float64(sepY), float64(w-inset)-u*4, float64(sepY), maxInt(2, thick/2), Black)
		for i, ln := range o.Weather {
			DrawTextCentered(img, w/2, weatherY+i*10*wScale, wScale, ln, Black)
		}
	}
	return img
}

// RenderText draws a simple title + body screen (POST /text).
func RenderText(width, height int, title, body string) *image.Gray {
	w, h := width, height
	if w < 200 {
		w = 758
	}
	if h < 200 {
		h = 1024
	}
	img := image.NewGray(image.Rect(0, 0, w, h))
	fillRect(img, 0, 0, w, h, White)
	u := float64(w) / 100.0
	inset := int(u * 3)
	rectOutline(img, inset, inset, w-2*inset, h-2*inset, maxInt(2, int(u*0.55)), Black)

	y := int(u * 9)
	if strings.TrimSpace(title) != "" {
		ts := maxInt(2, int(u*0.95))
		for _, ln := range WrapText(title, (w-int(u*14))/(6*ts), 3) {
			DrawTextCentered(img, w/2, y, ts, ln, Black)
			y += 10 * ts
		}
		y += int(u * 4)
		line(img, u*12, float64(y), float64(w)-u*12, float64(y), maxInt(2, int(u*0.5)), Black)
		y += int(u * 6)
	}
	bs := maxInt(2, int(u*0.7))
	maxLines := (h - y - int(u*8)) / (10 * bs)
	for _, ln := range WrapText(body, (w-int(u*14))/(6*bs), maxInt(1, maxLines)) {
		DrawText(img, int(u*7), y, bs, ln, Black)
		y += 10 * bs
	}
	return img
}

// --- primitives -----------------------------------------------------------

func fillRect(img *image.Gray, x, y, w, h int, c color.Gray) {
	b := img.Bounds()
	for yy := y; yy < y+h; yy++ {
		if yy < b.Min.Y || yy >= b.Max.Y {
			continue
		}
		for xx := x; xx < x+w; xx++ {
			if xx < b.Min.X || xx >= b.Max.X {
				continue
			}
			img.SetGray(xx, yy, c)
		}
	}
}

func rectOutline(img *image.Gray, x, y, w, h, thick int, c color.Gray) {
	fillRect(img, x, y, w, thick, c)
	fillRect(img, x, y+h-thick, w, thick, c)
	fillRect(img, x, y, thick, h, c)
	fillRect(img, x+w-thick, y, thick, h, c)
}

func roundedRectOutline(img *image.Gray, x, y, w, h, r, thick int, c color.Gray) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			dx := math.Max(float64(x+r-xx), float64(xx-(x+w-r-1)))
			dy := math.Max(float64(y+r-yy), float64(yy-(y+h-r-1)))
			var d float64
			if dx > 0 && dy > 0 {
				d = math.Hypot(dx, dy)
			} else {
				d = math.Max(dx, dy)
			}
			if d <= float64(r) && d > float64(r-thick) {
				img.SetGray(xx, yy, c)
			}
		}
	}
}

func disc(img *image.Gray, cx, cy, r float64, c color.Gray) {
	for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
		for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
			if math.Hypot(float64(x)-cx, float64(y)-cy) <= r {
				set(img, x, y, c)
			}
		}
	}
}

func circleOutline(img *image.Gray, cx, cy, r float64, thick int, c color.Gray) {
	for y := int(cy - r - 2); y <= int(cy+r+2); y++ {
		for x := int(cx - r - 2); x <= int(cx+r+2); x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			if math.Abs(d-r) <= float64(thick)/2 {
				set(img, x, y, c)
			}
		}
	}
}

// arc draws an arc of radius r around (cx, cy); angles in degrees where
// 0 = east, 90 = south (screen coordinates), so 15..165 is a smile.
func arc(img *image.Gray, cx, cy, r, startDeg, endDeg float64, thick int, c color.Gray) {
	steps := int(r * 4)
	if steps < 24 {
		steps = 24
	}
	var px, py float64
	for i := 0; i <= steps; i++ {
		a := (startDeg + (endDeg-startDeg)*float64(i)/float64(steps)) * math.Pi / 180
		x, y := cx+r*math.Cos(a), cy+r*math.Sin(a)
		if i > 0 {
			line(img, px, py, x, y, thick, c)
		}
		px, py = x, y
	}
}

func line(img *image.Gray, x1, y1, x2, y2 float64, thick int, c color.Gray) {
	length := math.Hypot(x2-x1, y2-y1)
	steps := int(length * 2)
	if steps < 1 {
		steps = 1
	}
	r := float64(thick) / 2
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		disc(img, x1+(x2-x1)*t, y1+(y2-y1)*t, r, c)
	}
}

func polygon(img *image.Gray, pts [][2]float64, c color.Gray) {
	minX, minY := pts[0][0], pts[0][1]
	maxX, maxY := minX, minY
	for _, p := range pts {
		minX, minY = math.Min(minX, p[0]), math.Min(minY, p[1])
		maxX, maxY = math.Max(maxX, p[0]), math.Max(maxY, p[1])
	}
	for y := int(minY); y <= int(maxY); y++ {
		for x := int(minX); x <= int(maxX); x++ {
			inside := false
			for i, j := 0, len(pts)-1; i < len(pts); j, i = i, i+1 {
				xi, yi := pts[i][0], pts[i][1]
				xj, yj := pts[j][0], pts[j][1]
				if (yi > float64(y)) != (yj > float64(y)) &&
					float64(x) < (xj-xi)*(float64(y)-yi)/(yj-yi)+xi {
					inside = !inside
				}
			}
			if inside {
				set(img, x, y, c)
			}
		}
	}
}

func set(img *image.Gray, x, y int, c color.Gray) {
	if image.Pt(x, y).In(img.Bounds()) {
		img.SetGray(x, y, c)
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// --- face parts -----------------------------------------------------------

func eye(img *image.Gray, cx, cy, r, pupilDX, pupilDY float64, blink bool) {
	if blink {
		line(img, cx-r*1.15, cy, cx+r*1.15, cy, maxInt(3, int(r*0.32)), Black)
		return
	}
	disc(img, cx+pupilDX, cy+pupilDY, r, Black)
	disc(img, cx+pupilDX-r*0.32, cy+pupilDY-r*0.36, r*0.30, White) // highlight
}

func happyEye(img *image.Gray, cx, cy, r float64, thick int) {
	arc(img, cx, cy+r*0.55, r, 195, 345, thick, Black) // ^ shape
}

func closedEye(img *image.Gray, cx, cy, r float64, thick int) {
	arc(img, cx, cy-r*0.45, r, 25, 155, thick, Black) // gentle U
}

func xEye(img *image.Gray, cx, cy, r float64, thick int) {
	line(img, cx-r, cy-r, cx+r, cy+r, thick, Black)
	line(img, cx-r, cy+r, cx+r, cy-r, thick, Black)
}

func brow(img *image.Gray, cx, cy, halfW, slope float64, thick int) {
	line(img, cx-halfW, cy+slope, cx+halfW, cy-slope, thick, Black)
}

func blush(img *image.Gray, cx, cy, u float64) {
	for i := -1; i <= 1; i++ {
		line(img, cx-u*2.6, cy+float64(i)*u*1.7, cx+u*2.6, cy+float64(i)*u*1.7-u*1.2, maxInt(2, int(u*0.55)), Gray)
	}
}

// sparkle draws a four-point star (Muse's badge).
func sparkle(img *image.Gray, cx, cy int, r float64, c color.Gray) {
	fcx, fcy := float64(cx), float64(cy)
	inner := r * 0.22
	pts := [][2]float64{
		{fcx, fcy - r}, {fcx + inner, fcy - inner}, {fcx + r, fcy}, {fcx + inner, fcy + inner},
		{fcx, fcy + r}, {fcx - inner, fcy + inner}, {fcx - r, fcy}, {fcx - inner, fcy - inner},
	}
	polygon(img, pts, c)
}

func clock(img *image.Gray, cx, cy, r float64, thick int) {
	circleOutline(img, cx, cy, r, thick, Black)
	line(img, cx, cy, cx, cy-r*0.62, thick, Black)
	line(img, cx, cy, cx+r*0.5, cy+r*0.25, thick, Black)
	disc(img, cx, cy, float64(thick)*0.7, Black)
}

func checkBadge(img *image.Gray, cx, cy, r float64, thick int) {
	circleOutline(img, cx, cy, r, thick, Black)
	line(img, cx-r*0.5, cy+r*0.05, cx-r*0.12, cy+r*0.48, thick+1, Black)
	line(img, cx-r*0.12, cy+r*0.48, cx+r*0.55, cy-r*0.45, thick+1, Black)
}

func bangBadge(img *image.Gray, cx, cy, r float64, thick int) {
	circleOutline(img, cx, cy, r, thick, Black)
	line(img, cx, cy-r*0.55, cx, cy+r*0.18, thick+2, Black)
	disc(img, cx, cy+r*0.52, float64(thick)*0.85, Black)
}
