package main

import (
	"fmt"
	"os"

	"github.com/richardelder2/soundingboard-agy/cli/internal/audit"
	"github.com/richardelder2/soundingboard-agy/cli/internal/compile"
	"github.com/richardelder2/soundingboard-agy/cli/internal/contextpack"
	"github.com/richardelder2/soundingboard-agy/cli/internal/hooks"
	"github.com/richardelder2/soundingboard-agy/cli/internal/okf"
	"github.com/richardelder2/soundingboard-agy/cli/internal/workspace"
)

const version = "3.1.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	var err error
	switch cmd {
	case "init":
		err = workspace.Init(".")
	case "status":
		err = workspace.Status(".")
	case "reindex":
		err = workspace.Reindex(".")
	case "graduate":
		move := false
		var draftPath string
		for _, a := range args {
			if a == "--move" || a == "-m" {
				move = true
			} else if draftPath == "" {
				draftPath = a
			}
		}
		if draftPath == "" {
			err = fmt.Errorf("usage: sb graduate [--move] <path-to-draft>")
		} else {
			err = workspace.Graduate(".", draftPath, move)
		}
	case "canon":
		unverifiedOnly := len(args) > 0 && args[0] == "--unverified"
		err = workspace.Canon(".", unverifiedOnly)
	case "threads":
		err = workspace.Threads(".")
	case "doctor":
		err = workspace.Doctor(".")
	case "context":
		mode, target := contextpack.ParseArgs(args)
		var packet string
		packet, err = contextpack.Format(".", mode, target)
		if err == nil {
			fmt.Print(packet)
		}
	case "hook":
		if len(args) == 0 {
			err = fmt.Errorf("usage: sb hook <session-start|pre-tool|post-tool>")
		} else {
			switch args[0] {
			case "session-start":
				err = hooks.SessionStart(os.Stdin, os.Stdout)
			case "pre-tool":
				err = hooks.PreToolUse(os.Stdin, os.Stdout)
			case "post-tool":
				err = hooks.PostToolUse(os.Stdin, os.Stdout)
			default:
				err = fmt.Errorf("unknown hook event %q (expected session-start, pre-tool, or post-tool)", args[0])
			}
		}
	case "audit":
		target := ""
		if len(args) > 0 {
			target = args[0]
		}
		err = audit.Run(".", target)
	case "okf-lint":
		dir := ""
		if len(args) > 0 {
			dir = args[0]
		}
		err = okf.Lint(dir)
	case "compile":
		out := "manuscript.html"
		if len(args) > 0 {
			out = args[0]
		}
		err = compile.HTML(".", out)
	case "version", "--version", "-v":
		fmt.Printf("sb %s\n", version)
	case "help", "--help", "-h":
		printUsage()
	default:
		err = fmt.Errorf("unknown command %q (run 'sb help')", cmd)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "sb error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`sb — Soundingboard Local-First Novel CLI

Usage:
  sb init                  Scaffold local-first workspace (writers_room, stages, manuscript)
  sb status                Show scene/chapter counts and word totals
  sb reindex               Rebuild manuscript.json from manuscript/scenes and chapters
  sb graduate [--move] <f> Promote draft to manuscript/scenes/sc-XXXX.md and harvest canon
  sb canon [--unverified]  Inspect canon.md entries and [unverified] tags
  sb threads               Summarize active and resolved threads in threads.md
  sb doctor                Validate workspace structure, manifest sync, and canon health
  sb context [mode] [t]    Assemble a token-disciplined context packet
  sb hook <event>          Handle Antigravity lifecycle hooks (JSON stdin/stdout)
  sb audit [path]          Run deterministic diagnostics (skips writers_room/ by default)
  sb okf-lint [dir]        Validate OKF markdown files
  sb compile [out.html]    Compile chapter playlists or scenes into print-ready HTML
  sb version               Print CLI version`)
}
