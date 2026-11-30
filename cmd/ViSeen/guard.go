package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/erinwnash/ViSeen/internal/term"
)

const (
	flagNoRemap256          = "no-256-remap"
	flagNoTrueColorSuppress = "no-truecolor-suppress"
	flagNoPromptGuard       = "no-prompt-guard"
)

// GuardSettings controls ViSeen's universal color-hijack protections.
// All protections default to true (enabled) and can be toggled off individually
// or all at once via "ViSeen guard off" / "ViSeen yolo".
type GuardSettings struct {
	Remap256          bool // Remap ANSI 256-color slots (16..255) via OSC 4
	SuppressTrueColor bool // Unset COLORTERM in shell hooks & ViSeen run
	PromptGuard       bool // Re-apply ViSeen init on every shell prompt
}

func configDir() (string, error) {
	p, err := configPath()
	if err != nil {
		return "", err
	}
	return filepath.Dir(p), nil
}

func isYOLOEnv() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("VISEEN_YOLO")))
	return v == "1" || v == "true" || v == "yes" || v == "on"
}

func loadGuardSettings() GuardSettings {
	if isYOLOEnv() {
		return GuardSettings{
			Remap256:          false,
			SuppressTrueColor: false,
			PromptGuard:       false,
		}
	}
	dir, err := configDir()
	if err != nil {
		return GuardSettings{Remap256: true, SuppressTrueColor: true, PromptGuard: true}
	}
	exists := func(name string) bool {
		_, err := os.Stat(filepath.Join(dir, name))
		return err == nil
	}
	return GuardSettings{
		Remap256:          !exists(flagNoRemap256),
		SuppressTrueColor: !exists(flagNoTrueColorSuppress),
		PromptGuard:       !exists(flagNoPromptGuard),
	}
}

func setGuardFlag(flagName string, enabled bool) error {
	dir, err := configDir()
	if err != nil {
		return err
	}
	path := filepath.Join(dir, flagName)
	if enabled {
		// Enabled = remove the "no-*" opt-out file.
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	// Disabled = create the "no-*" opt-out file safely.
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if fi, err := os.Lstat(path); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to write through symlink: %s", path)
	}
	return os.WriteFile(path, []byte("off\n"), 0o600)
}

func (g GuardSettings) ApplyOptions() term.ApplyOptions {
	return term.ApplyOptions{Remap256: g.Remap256}
}

func cmdGuard(args []string) error {
	if len(args) == 0 || args[0] == "status" {
		printGuardStatus()
		return nil
	}

	switch strings.ToLower(args[0]) {
	case "on":
		for _, f := range []string{flagNoRemap256, flagNoTrueColorSuppress, flagNoPromptGuard} {
			if err := setGuardFlag(f, true); err != nil {
				return err
			}
		}
		fmt.Println("Universal guard enabled (256-color remap, TrueColor suppression, prompt guard: ON).")
		_ = cmdInit(nil)
		return nil

	case "off", "yolo":
		for _, f := range []string{flagNoRemap256, flagNoTrueColorSuppress, flagNoPromptGuard} {
			if err := setGuardFlag(f, false); err != nil {
				return err
			}
		}
		fmt.Println("YOLO mode enabled (all universal guards OFF — apps may use raw 256/TrueColor).")
		return nil

	case "set":
		if len(args) != 3 {
			return fmt.Errorf("usage: ViSeen guard set <remap256|truecolor|prompt> <on|off>")
		}
		var flagName string
		switch strings.ToLower(args[1]) {
		case "remap256", "256":
			flagName = flagNoRemap256
		case "truecolor", "colorterm":
			flagName = flagNoTrueColorSuppress
		case "prompt":
			flagName = flagNoPromptGuard
		default:
			return fmt.Errorf("unknown guard option %q (valid: remap256, truecolor, prompt)", args[1])
		}
		var enabled bool
		switch strings.ToLower(args[2]) {
		case "on", "true", "1", "yes":
			enabled = true
		case "off", "false", "0", "no":
			enabled = false
		default:
			return fmt.Errorf("invalid value %q (use on or off)", args[2])
		}
		if err := setGuardFlag(flagName, enabled); err != nil {
			return err
		}
		printGuardStatus()
		return nil

	default:
		return fmt.Errorf("unknown guard subcommand %q (valid: status, on, off, set)", args[0])
	}
}

func printGuardStatus() {
	g := loadGuardSettings()
	yn := func(b bool) string {
		if b {
			return "ON"
		}
		return "OFF (YOLO)"
	}
	fmt.Printf("ViSeen Universal Guard Status:\n")
	fmt.Printf("  remap256  (OSC 4 slots 16..255):   %s\n", yn(g.Remap256))
	fmt.Printf("  truecolor (suppress COLORTERM):    %s\n", yn(g.SuppressTrueColor))
	fmt.Printf("  prompt    (re-apply on prompt):    %s\n", yn(g.PromptGuard))
	if isYOLOEnv() {
		fmt.Printf("  note: VISEEN_YOLO=1 environment override is active\n")
	}
}
