// agentface is the on-Kindle daemon: an HTTP server that renders Muse /
// Claude Code expressions onto the e-ink panel. Configuration comes from
// AGENTFACE_* environment variables; see kindle/extensions/agentface/
// agentface.conf.example and docs/INSTALL.md.
//
//	agentface            run the server (normal use, via start.sh)
//	agentface render <agent> <state> <message> <out.png> [w h]
//	                     render one face to a PNG file (preview/testing)
package main

import (
	"fmt"
	"image/png"
	"log"
	"os"
	"strconv"

	"github.com/tamago797/kindle6-agent-face/internal/face"
	"github.com/tamago797/kindle6-agent-face/internal/server"
)

func main() {
	log.SetFlags(log.LstdFlags)
	if len(os.Args) > 1 && os.Args[1] == "render" {
		if err := renderCmd(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	}
	if len(os.Args) > 1 && (os.Args[1] == "version" || os.Args[1] == "--version") {
		fmt.Println("agentface", server.Version)
		return
	}
	cfg := server.ConfigFromEnv()
	if cfg.Hello == "" {
		if ip := server.LocalIP(); ip != "" {
			cfg.Hello = "READY " + ip + cfg.Addr
		}
	}
	if err := server.New(cfg).Run(); err != nil {
		log.Fatalf("agentface: %v", err)
	}
}

func renderCmd(args []string) error {
	if len(args) < 4 {
		return fmt.Errorf("usage: agentface render <muse|claude-code> <state> <message> <out.png> [width height]")
	}
	agent, ok := face.NormalizeAgent(args[0])
	if !ok {
		return fmt.Errorf("unknown agent %q", args[0])
	}
	st, ok := face.NormalizeState(args[1])
	if !ok {
		return fmt.Errorf("unknown state %q", args[1])
	}
	w, h := 1264, 1680
	if len(args) >= 6 {
		w, _ = strconv.Atoi(args[4])
		h, _ = strconv.Atoi(args[5])
	}
	img := face.Render(face.Options{Width: w, Height: h, Agent: agent, State: st, Message: args[2]})
	f, err := os.Create(args[3])
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
