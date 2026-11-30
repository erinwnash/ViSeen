package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/erinwnash/ViSeen/internal/codec"
	"github.com/erinwnash/ViSeen/internal/color"
	"github.com/erinwnash/ViSeen/internal/term"
)

// cmdRun executes a child command while filtering its stdout/stderr through
// ViSeen's real-time TrueColor & rogue-OSC stream enforcer.
func cmdRun(args []string) error {
	yolo := isYOLOEnv()
	i := 0
	for i < len(args) {
		if args[i] == "--yolo" {
			yolo = true
			i++
		} else if args[i] == "--" {
			i++
			break
		} else {
			break
		}
	}
	if i >= len(args) {
		return errors.New("usage: ViSeen run [--yolo] <command> [args...]")
	}

	st := codec.DefaultState()
	if phrase, err := loadSavedPhrase(); err == nil {
		if decoded, derr := codec.Decode(phrase); derr == nil {
			st = decoded
		}
	}
	guard := loadGuardSettings()
	pal := color.Generate(st)

	if !yolo {
		_ = term.ApplyPaletteWithOptions(pal, guard.ApplyOptions())
	}

	cmd := exec.Command(args[i], args[i+1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = term.NewColorFilter(os.Stdout, st, yolo)
	cmd.Stderr = term.NewColorFilter(os.Stderr, st, yolo)

	// Strip COLORTERM from child environment when TrueColor suppression is active.
	if !yolo && guard.SuppressTrueColor {
		env := make([]string, 0, len(os.Environ()))
		for _, kv := range os.Environ() {
			if strings.HasPrefix(strings.ToUpper(kv), "COLORTERM=") {
				continue
			}
			env = append(env, kv)
		}
		cmd.Env = env
	}

	runErr := cmd.Run()

	// Re-apply palette on exit so no child program can leave the terminal hijacked.
	if !yolo {
		_ = term.ApplyPaletteWithOptions(pal, guard.ApplyOptions())
	}

	if runErr != nil {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			os.Exit(exitErr.ExitCode())
		}
		return fmt.Errorf("run %q: %w", args[i], runErr)
	}
	return nil
}
