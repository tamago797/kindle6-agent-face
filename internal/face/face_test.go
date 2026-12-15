package face

import "testing"

func TestNormalize(t *testing.T) {
	if a, ok := NormalizeAgent("ClaudeCode"); !ok || a != AgentClaudeCode {
		t.Fatalf("claude alias: %q %v", a, ok)
	}
	if a, ok := NormalizeAgent("muse"); !ok || a != AgentMuse {
		t.Fatalf("muse: %q %v", a, ok)
	}
	if _, ok := NormalizeAgent("gpt"); ok {
		t.Fatal("unknown agent accepted")
	}
	if s, ok := NormalizeState("success"); !ok || s != "done" {
		t.Fatalf("success alias: %q %v", s, ok)
	}
	if _, ok := NormalizeState("dancing"); ok {
		t.Fatal("unknown state accepted")
	}
}

func TestRenderSizes(t *testing.T) {
	for _, wh := range [][2]int{{1264, 1680}, {758, 1024}, {1072, 1448}} {
		for _, st := range States {
			img := Render(Options{Width: wh[0], Height: wh[1], Agent: AgentClaudeCode, State: st, Message: "hello kindle", Frame: 1})
			if img.Bounds().Dx() != wh[0] || img.Bounds().Dy() != wh[1] {
				t.Fatalf("%s %v: got %v", st, wh, img.Bounds())
			}
			// Face must actually draw black pixels, not a blank page.
			black := 0
			for _, p := range img.Pix {
				if p < 60 {
					black++
				}
			}
			if black < 1000 {
				t.Fatalf("%s %v: only %d dark pixels", st, wh, black)
			}
		}
	}
}

func TestWrapText(t *testing.T) {
	lines := WrapText("the quick brown fox jumps over the lazy dog again and again", 12, 2)
	if len(lines) != 2 {
		t.Fatalf("want 2 lines, got %v", lines)
	}
	for _, l := range lines {
		if len([]rune(l)) > 12 {
			t.Fatalf("line too long: %q", l)
		}
	}
}
