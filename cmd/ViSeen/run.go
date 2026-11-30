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
	noGuard := isNoGuardEnv()
	i := 0
	for i < len(args) {
		if args[i] == "--no-guard" {
			noGuard = true
			i++
		} else if args[i] == "--" {
			i++
			break
		} else {
			break
		}
	}
	if i >= len(args) {
		return errors.New("usage: ViSeen --run COMMAND")
	}

	st := codec.DefaultState()
	if phrase, err := loadSavedPhrase(); err == nil {
		if decoded, derr := codec.Decode(phrase); derr == nil {
			st = decoded
		}
	}
	guard := loadGuardSettings()
	pal := color.Generate(st)

	if !noGuard {
		_ = term.ApplyPaletteWithOptions(pal, guard.ApplyOptions())
	}

	cmd := exec.Command(args[i], args[i+1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = term.NewColorFilter(os.Stdout, st, noGuard)
	cmd.Stderr = term.NewColorFilter(os.Stderr, st, noGuard)

	// Strip COLORTERM from child environment when TrueColor suppression is active.
	if !noGuard && guard.SuppressTrueColor {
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
	if !noGuard {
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
