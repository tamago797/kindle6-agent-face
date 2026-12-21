package server

// Tap-to-exit: tapping the Kindle screen N times quickly (default 5 taps
// within 3 seconds) stops the daemon and restores the Kindle UI, so you
// never need KUAL / SSH / reboot to get out of the face screen.
//
// Reads evdev directly (/dev/input/event*). 7th-generation Kindles
// (KT2/PW3/Voyage) expose the touchscreen there; the device is found via
// /proc/bus/input/devices, falling back to event0..event3.

import (
	"encoding/binary"
	"log"
	"os"
	"runtime"
	"strings"
	"time"
)

const (
	evKey            = 0x01
	evAbs            = 0x03
	btnTouch         = 0x14a
	absX             = 0x00
	absY             = 0x01
	absMTPositionX   = 0x35
	absMTPositionY   = 0x36
	absMTTrackingID  = 0x39
	tapDebounce      = 150 * time.Millisecond
)

// tapCounter counts taps inside a sliding window.
type tapCounter struct {
	need   int
	window time.Duration
	taps   []time.Time
	last   time.Time
}

// add records a tap at t; returns true when the exit gesture completes.
func (c *tapCounter) add(t time.Time) bool {
	if !c.last.IsZero() && t.Sub(c.last) < tapDebounce {
		return false // BTN_TOUCH + ABS_MT_TRACKING_ID for the same touch
	}
	c.last = t
	cutoff := t.Add(-c.window)
	kept := c.taps[:0]
	for _, prev := range c.taps {
		if prev.After(cutoff) {
			kept = append(kept, prev)
		}
	}
	c.taps = append(kept, t)
	return len(c.taps) >= c.need
}

func isTapEvent(typ, code uint16, value int32) bool {
	return (typ == evKey && code == btnTouch && value == 1) ||
		(typ == evAbs && code == absMTTrackingID && value >= 0)
}

// touchDevices lists likely touchscreen evdev nodes.
func touchDevices() []string {
	var found []string
	if data, err := os.ReadFile("/proc/bus/input/devices"); err == nil {
		for _, block := range strings.Split(string(data), "\n\n") {
			lower := strings.ToLower(block)
			if !strings.Contains(lower, "touch") && !strings.Contains(lower, "zforce") &&
				!strings.Contains(lower, "cyttsp") && !strings.Contains(lower, "goodix") &&
				!strings.Contains(lower, "elan") && !strings.Contains(lower, "wacom") {
				continue
			}
			for _, field := range strings.Fields(block) {
				if strings.HasPrefix(field, "event") {
					found = append(found, "/dev/input/"+field)
				}
			}
		}
	}
	if len(found) == 0 {
		for _, n := range []string{"event0", "event1", "event2", "event3"} {
			if _, err := os.Stat("/dev/input/" + n); err == nil {
				found = append(found, "/dev/input/"+n)
			}
		}
	}
	return found
}

type touchEvent struct {
	typ, code uint16
	value     int32
	at        time.Time
}

// swipeRight reports whether a touch from (x0,y0) to (x1,y1) is a
// rightward swipe. Coordinates are raw device units (KT2 reports
// roughly panel pixels).
func swipeRight(x0, y0, x1, y1 int32) bool {
	dx, dy := x1-x0, y1-y0
	if dy < 0 {
		dy = -dy
	}
	return dx > 120 && dx > dy*3/2
}

func (s *Server) touchLoop() {
	devices := touchDevices()
	if len(devices) == 0 {
		log.Printf("touch gestures: no touch device found, disabled")
		return
	}
	log.Printf("touch gestures: swipe right rotates 90deg CW, %d taps exit, on %v", s.cfg.TapExitCount, devices)
	events := make(chan touchEvent, 64)
	for _, dev := range devices {
		go readTouchDevice(dev, events)
	}
	var times []time.Time
	var lastTap time.Time
	var down bool
	var x0, y0, x1, y1 int32
	var havePos bool
	for {
		select {
		case <-s.done:
			return
		case ev := <-events:
			switch {
			case ev.typ == evAbs && (ev.code == absMTPositionX || ev.code == absX):
				x1 = ev.value
				if down && !havePos {
					x0, havePos = x1, true
				}
			case ev.typ == evAbs && (ev.code == absMTPositionY || ev.code == absY):
				y1 = ev.value
				if down && y0 == 0 {
					y0 = y1
				}
			case isTapEvent(ev.typ, ev.code, ev.value):
				down, havePos = true, false
				x0, y0 = x1, y1
				if !lastTap.IsZero() && ev.at.Sub(lastTap) < tapDebounce {
					continue
				}
				lastTap = ev.at
				cutoff := ev.at.Add(-s.cfg.TapExitWindow)
				kept := times[:0]
				for _, prev := range times {
					if prev.After(cutoff) {
						kept = append(kept, prev)
					}
				}
				times = append(kept, ev.at)
				if len(times) >= s.cfg.TapExitCount {
					log.Printf("touch gestures: %d taps, exiting", s.cfg.TapExitCount)
					s.shutdown("tap-exit")
					return
				}
			case (ev.typ == evKey && ev.code == btnTouch && ev.value == 0) ||
				(ev.typ == evAbs && ev.code == absMTTrackingID && ev.value == -1):
				if down && swipeRight(x0, y0, x1, y1) {
					times = nil // a swipe is not part of a tap sequence
					s.mu.Lock()
					s.rotation = (s.rotation + 90) % 360
					rot := s.rotation
					s.mu.Unlock()
					log.Printf("touch gestures: swipe right dx=%d, rotate to %ddeg", x1-x0, rot)
					s.paint(true)
				}
				down = false
			}
		}
	}
}

func readTouchDevice(path string, events chan<- touchEvent) {
	f, err := os.Open(path)
	if err != nil {
		log.Printf("tap-exit: cannot open %s: %v", path, err)
		return
	}
	defer f.Close()
	// struct input_event: timeval + u16 type + u16 code + s32 value.
	// 32-bit ARM (KT2/PW3/Voyage): 16 bytes; 64-bit: 24 bytes.
	size, typeOff := 16, 8
	if runtime.GOARCH == "arm64" || runtime.GOARCH == "amd64" {
		size, typeOff = 24, 16
	}
	buf := make([]byte, size)
	for {
		if _, err := readFull(f, buf); err != nil {
			log.Printf("tap-exit: %s read ended: %v", path, err)
			return
		}
		typ := binary.LittleEndian.Uint16(buf[typeOff:])
		code := binary.LittleEndian.Uint16(buf[typeOff+2:])
		value := int32(binary.LittleEndian.Uint32(buf[typeOff+4:]))
		select {
		case events <- touchEvent{typ: typ, code: code, value: value, at: time.Now()}:
		default:
		}
	}
}

func readFull(f *os.File, buf []byte) (int, error) {
	n := 0
	for n < len(buf) {
		m, err := f.Read(buf[n:])
		n += m
		if err != nil {
			return n, err
		}
	}
	return n, nil
}
