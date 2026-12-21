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

func (s *Server) touchLoop() {
	devices := touchDevices()
	if len(devices) == 0 {
		log.Printf("tap gestures: no touch device found, disabled")
		return
	}
	log.Printf("tap gestures: 4 taps rotate 90deg CW, %d taps exit, on %v", s.cfg.TapExitCount, devices)
	taps := make(chan time.Time, 16)
	for _, dev := range devices {
		go readTouchDevice(dev, taps)
	}
	var times []time.Time
	var last time.Time
	var rotateTimer <-chan time.Time
	for {
		select {
		case <-s.done:
			return
		case <-rotateTimer:
			// 4 taps and no 5th followed: rotate.
			rotateTimer = nil
			times = nil
			s.mu.Lock()
			s.rotation = (s.rotation + 90) % 360
			rot := s.rotation
			s.mu.Unlock()
			log.Printf("tap gestures: rotate to %ddeg", rot)
			s.paint(true)
		case t := <-taps:
			if !last.IsZero() && t.Sub(last) < tapDebounce {
				continue
			}
			last = t
			cutoff := t.Add(-s.cfg.TapExitWindow)
			kept := times[:0]
			for _, prev := range times {
				if prev.After(cutoff) {
					kept = append(kept, prev)
				}
			}
			times = append(kept, t)
			switch {
			case len(times) >= s.cfg.TapExitCount:
				log.Printf("tap gestures: %d taps, exiting", s.cfg.TapExitCount)
				s.shutdown("tap-exit")
				return
			case len(times) == s.cfg.TapExitCount-1:
				// Wait briefly: a 5th tap means exit, not rotate.
				rotateTimer = time.After(700 * time.Millisecond)
			}
		}
	}
}

func readTouchDevice(path string, taps chan<- time.Time) {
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
		if isTapEvent(typ, code, value) {
			select {
			case taps <- time.Now():
			default:
			}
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
