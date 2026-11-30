package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/erinwnash/ViSeen/internal/codec"
	"github.com/erinwnash/ViSeen/internal/color"
	"github.com/erinwnash/ViSeen/internal/term"
)

// version is overridden at build time via -ldflags="-X main.version=v1.0.0".
var version = "dev"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "ViSeen: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return nil
	}

	switch args[0] {
	case "presets", "list":
		return cmdPresets()
	case "apply":
		return cmdApply(args[1:])
	case "init":
		return cmdInit(args[1:])
	case "tune":
		return cmdTune(args[1:])
	case "run":
		return cmdRun(args[1:])
	case "guard":
		return cmdGuard(args[1:])
	case "yolo":
		return cmdGuard([]string{"off"})
	case "install-hook":
		return cmdInstallHook(args[1:])
	case "uninstall-hook":
		return cmdUninstallHook(args[1:])
	case "uninstall":
		return cmdUninstall()
	case "export":
		return cmdExport(args[1:])
	case "current":
		return cmdCurrent()
	case "reset":
		return term.ResetPalette()
	case "version", "--version", "-v":
		fmt.Printf("ViSeen %s\n", version)
		return nil
	case "help", "--help", "-h":
		printUsage()
		return nil
	default:
		if _, ok := lookupPreset(args[0]); ok {
			return cmdApply(args)
		}
		return fmt.Errorf("unknown command %q (run 'ViSeen help' or 'ViSeen presets')", args[0])
	}
}

func cmdApply(args []string) error {
	syncFoot := false
	yolo := isYOLOEnv()
	var phraseParts []string
	for _, a := range args {
		if a == "--sync-foot" {
			syncFoot = true
			continue
		}
		if a == "--yolo" {
			yolo = true
			continue
		}
		if strings.HasPrefix(a, "-") {
			return fmt.Errorf("unknown flag %q for apply", a)
		}
		phraseParts = append(phraseParts, a)
	}
	if len(phraseParts) == 0 {
		return errors.New("usage: ViSeen apply [--sync-foot] [--yolo] <preset|word1-word2-word3>")
	}
	var st codec.State
	if len(phraseParts) == 1 {
		if pr, ok := lookupPreset(phraseParts[0]); ok {
			st = pr.State
		} else {
			var err error
			st, err = codec.Decode(phraseParts[0])
			if err != nil {
				return err
			}
		}
	} else {
		var err error
		st, err = codec.Decode(strings.Join(phraseParts, "-"))
		if err != nil {
			return err
		}
	}
	canonical := codec.MustEncode(st)
	pal := color.Generate(st)

	opts := loadGuardSettings().ApplyOptions()
	if yolo {
		opts.Remap256 = false
	}
	if err := term.ApplyPaletteWithOptions(pal, opts); err != nil {
		return err
	}
	path, err := savePhrase(canonical)
	if err != nil {
		return err
	}
	fmt.Printf("Applied %s (%s, %.2f:1, %dK) -> %s\n", canonical, pal.ThemeName, pal.ActualContrast, pal.Kelvin, path)
	if syncFoot {
		footPath, err := term.SyncFootConfig(pal, canonical)
		if err != nil {
			return err
		}
		fmt.Printf("Synced foot config -> %s\n", footPath)
	}
	return nil
}

// cmdInit is the silent fast-path (<5ms) invoked by shell startup hooks.
func cmdInit(args []string) error {
	yolo := isYOLOEnv()
	for _, a := range args {
		if a == "--yolo" {
			yolo = true
		}
	}
	phrase, err := loadSavedPhrase()
	if err != nil {
		if os.IsNotExist(err) {
			// No saved config yet; exit cleanly without disturbing shell startup.
			return nil
		}
		// Never break a user's shell login on corrupt config.
		return nil
	}
	st, err := codec.Decode(phrase)
	if err != nil {
		return nil
	}
	opts := loadGuardSettings().ApplyOptions()
	if yolo {
		opts.Remap256 = false
	}
	_ = term.ApplyPaletteWithOptions(color.Generate(st), opts)
	return nil
}

func cmdTune(args []string) error {
	syncFoot := false
	for _, a := range args {
		if a == "--sync-foot" {
			syncFoot = true
		} else {
			return fmt.Errorf("unknown flag %q for tune", a)
		}
	}
	return runTune(syncFoot)
}

func cmdInstallHook(args []string) error {
	shellName := ""
	for i := 0; i < len(args); i++ {
		if args[i] == "--shell" && i+1 < len(args) {
			shellName = args[i+1]
			i++
		} else if strings.HasPrefix(args[i], "--shell=") {
			shellName = strings.TrimPrefix(args[i], "--shell=")
		} else {
			return fmt.Errorf("unknown argument %q for install-hook", args[i])
		}
	}
	target, already, err := installHook(shellName)
	if err != nil {
		return err
	}
	if already {
		fmt.Printf("Hook already installed in %s\n", target)
	} else {
		fmt.Printf("Installed ViSeen init hook in %s\n", target)
	}
	return nil
}

func cmdUninstallHook(args []string) error {
	shellName := ""
	for i := 0; i < len(args); i++ {
		if args[i] == "--shell" && i+1 < len(args) {
			shellName = args[i+1]
			i++
		} else if strings.HasPrefix(args[i], "--shell=") {
			shellName = strings.TrimPrefix(args[i], "--shell=")
		} else {
			return fmt.Errorf("unknown argument %q for uninstall-hook", args[i])
		}
	}
	target, removed, err := uninstallHook(shellName)
	if err != nil {
		return err
	}
	if removed {
		fmt.Printf("Removed ViSeen init hook from %s\n", target)
	} else {
		fmt.Printf("No ViSeen hook found in %s\n", target)
	}
	return nil
}

func cmdExport(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: ViSeen export <foot|alacritty|windows-terminal|wezterm> [phrase]")
	}
	format := args[0]
	var phrase string
	if len(args) > 1 {
		phrase = strings.Join(args[1:], "-")
	} else {
		var err error
		phrase, err = loadSavedPhrase()
		if err != nil {
			if os.IsNotExist(err) {
				phrase = codec.MustEncode(codec.DefaultState())
			} else {
				return err
			}
		}
	}
	st, err := codec.Decode(phrase)
	if err != nil {
		return err
	}
	canonical := codec.MustEncode(st)
	pal := color.Generate(st)
	out, err := exportPalette(format, pal, canonical)
	if err != nil {
		return err
	}
	fmt.Print(out)
	return nil
}

func cmdCurrent() error {
	phrase, err := loadSavedPhrase()
	if err != nil {
		if os.IsNotExist(err) {
			def := codec.DefaultState()
			fmt.Printf("No saved configuration yet. Default: %s\n", codec.MustEncode(def))
			return nil
		}
		return err
	}
	st, err := codec.Decode(phrase)
	if err != nil {
		return err
	}
	pal := color.Generate(st)
	mode := "Dark"
	if pal.IsLight {
		mode = "Light"
	}
	fmt.Printf("%s  (%s | %s | WCAG %.2f:1 | %dK | BG %s | FG %s)\n",
		phrase, pal.ThemeName, mode, pal.ActualContrast, pal.Kelvin, pal.Background.Hex(), pal.Foreground.Hex())
	return nil
}

func printUsage() {
	fmt.Print(`ViSeen - Portable cross-platform eye-safe terminal configurator

Quick Safe Templates (instant apply & save):
  ViSeen dark                                  Low-glare warm charcoal (default)
  ViSeen light                                 Soft daylight paper stone
  ViSeen sepia                                 Warm sepia book paper (4000K)
  ViSeen amber                                 Night amber blue-light filter (2700K)
  ViSeen forest                                Calm green-tinted dark mode
  ViSeen nord                                  Cool balanced slate dark mode
  ViSeen mono                                  Monochrome amber CRT
  ViSeen presets                               List all templates with colors & phrases

Commands:
  ViSeen tune [--sync-foot]                    Interactive live tuner (arrows/hjkl, 1-7 presets)
  ViSeen apply [--sync-foot] [--yolo] <name>   Apply a template name or 3-word phrase
  ViSeen current                               Show active palette, colors, and WCAG contrast
  ViSeen reset                                 Restore terminal default colors
  ViSeen install-hook [--shell <shell>]        Auto-apply on shell startup (bash|zsh|fish|pwsh|cmd)
  ViSeen uninstall-hook [--shell <shell>]      Remove shell startup hook
  ViSeen guard [status|on|off|set <opt> <val>] Configure universal guards (remap256|truecolor|prompt)
  ViSeen yolo                                  Turn off universal guards (raw app colors)
  ViSeen run [--yolo] <cmd> [args...]          Run a TUI/CLI through real-time color guard
  ViSeen export <format> [phrase]              Export config (foot|alacritty|windows-terminal|wezterm)
  ViSeen uninstall                             Reset colors, remove hooks, config, and binary
  ViSeen version                               Print version information
`)
}
