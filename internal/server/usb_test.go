package server

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseUSBCommand(t *testing.T) {
	cmd, ok := parseUSBCommand([]byte(`{"agent":"claude-code","state":"thinking","message":"hi"}`))
	if !ok || cmd.Agent != "claude-code" || cmd.State != "thinking" || cmd.Message != "hi" {
		t.Fatalf("json parse: %+v ok=%v", cmd, ok)
	}
	cmd, ok = parseUSBCommand([]byte("muse working via usb cable\n"))
	if !ok || cmd.Agent != "muse" || cmd.State != "working" || cmd.Message != "via usb cable" {
		t.Fatalf("plain parse: %+v ok=%v", cmd, ok)
	}
	if _, ok = parseUSBCommand([]byte("  ")); ok {
		t.Fatal("empty should not parse")
	}
	if _, ok = parseUSBCommand([]byte("{bad json")); ok {
		t.Fatal("bad json should not parse")
	}
}

func TestCheckCommandFileAppliesAndRemoves(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "command.json")
	if err := os.WriteFile(path, []byte(`{"agent":"muse","state":"done","message":"usb ok"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s := New(Config{Width: 600, Height: 800, Display: "none", CommandFile: path})
	s.checkCommandFile()
	if s.st.Agent != "muse" || s.st.State != "done" || s.st.Message != "usb ok" {
		t.Fatalf("state not applied: %+v", s.st)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("command file should be removed after processing")
	}
	if _, err := os.Stat(filepath.Join(dir, "command-result.json")); err != nil {
		t.Fatal("result file should exist:", err)
	}
	// Second check with no file is a no-op.
	s.checkCommandFile()
}
