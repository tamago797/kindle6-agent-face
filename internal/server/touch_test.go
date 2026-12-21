package server

import (
	"testing"
	"time"
)

func TestTapCounterFiveQuickTaps(t *testing.T) {
	c := &tapCounter{need: 5, window: 3 * time.Second}
	base := time.Now()
	for i := 0; i < 4; i++ {
		if c.add(base.Add(time.Duration(i) * 300 * time.Millisecond)) {
			t.Fatalf("tap %d should not exit yet", i+1)
		}
	}
	if !c.add(base.Add(1200 * time.Millisecond)) {
		t.Fatal("5th quick tap should exit")
	}
}

func TestTapCounterSlowTapsDoNotExit(t *testing.T) {
	c := &tapCounter{need: 5, window: 3 * time.Second}
	base := time.Now()
	for i := 0; i < 6; i++ {
		if c.add(base.Add(time.Duration(i) * 2 * time.Second)) {
			t.Fatalf("slow tap %d should not exit", i+1)
		}
	}
}

func TestTapCounterDebounce(t *testing.T) {
	c := &tapCounter{need: 2, window: 3 * time.Second}
	base := time.Now()
	c.add(base)
	if c.add(base.Add(50 * time.Millisecond)) {
		t.Fatal("same-touch duplicate event must be debounced")
	}
	if !c.add(base.Add(400 * time.Millisecond)) {
		t.Fatal("second real tap should exit")
	}
}

func TestIsTapEvent(t *testing.T) {
	if !isTapEvent(evKey, btnTouch, 1) || isTapEvent(evKey, btnTouch, 0) {
		t.Fatal("BTN_TOUCH down only")
	}
	if !isTapEvent(evAbs, absMTTrackingID, 42) || isTapEvent(evAbs, absMTTrackingID, -1) {
		t.Fatal("ABS_MT_TRACKING_ID >= 0 only")
	}
}

func TestSwipeRight(t *testing.T) {
	if !swipeRight(100, 400, 400, 420) {
		t.Fatal("clear right swipe")
	}
	if swipeRight(400, 400, 100, 400) {
		t.Fatal("left swipe must not rotate")
	}
	if swipeRight(100, 400, 180, 400) {
		t.Fatal("short move is a tap, not swipe")
	}
	if swipeRight(100, 100, 300, 500) {
		t.Fatal("mostly vertical must not rotate")
	}
}
