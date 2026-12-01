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
	cleanupOldBinary()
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

	cmd := strings.ToLower(strings.TrimPrefix(args[0], "--"))
	rest := args[1:]

	switch cmd {
	case "presets", "list", "list-presets":
		return cmdPresets()
	case "apply":
		return cmdApply(rest)
	case "init":
		return cmdInit(rest)
	case "tune":
		return cmdTune(rest)
	case "run":
		return cmdRun(rest)
	case "guard":
		return cmdGuard(rest)
	case "guard-status":
		return cmdGuard([]string{"status"})
	case "guard-on":
		return cmdGuard([]string{"on"})
	case "guard-off":
		return cmdGuard([]string{"off"})
	case "guard-remap256-on":
		return cmdGuard([]string{"set", "remap256", "on"})
	case "guard-remap256-off":
		return cmdGuard([]string{"set", "remap256", "off"})
	case "guard-truecolor-on":
		return cmdGuard([]string{"set", "truecolor", "on"})
	case "guard-truecolor-off":
		return cmdGuard([]string{"set", "truecolor", "off"})
	case "guard-prompt-on":
		return cmdGuard([]string{"set", "prompt", "on"})
	case "guard-prompt-off":
		return cmdGuard([]string{"set", "prompt", "off"})
	case "install-hook":
		return cmdInstallHook(rest)
	case "install-hook-bash", "install-hook-zsh", "install-hook-fish", "install-hook-pwsh", "install-hook-cmd":
		return cmdInstallHook([]string{"--shell", strings.TrimPrefix(cmd, "install-hook-")})
	case "uninstall-hook":
		return cmdUninstallHook(rest)
	case "uninstall-hook-bash", "uninstall-hook-zsh", "uninstall-hook-fish", "uninstall-hook-pwsh", "uninstall-hook-cmd":
		return cmdUninstallHook([]string{"--shell", strings.TrimPrefix(cmd, "uninstall-hook-")})
	case "uninstall", "remove":
		return cmdUninstall()
	case "update", "self-update":
		return cmdUpdate()
	case "export":
		return cmdExport(rest)
	case "export-foot", "export-alacritty", "export-windows-terminal", "export-wezterm":
		return cmdExport(append([]string{strings.TrimPrefix(cmd, "export-")}, rest...))
	case "current", "status":
		return cmdCurrent()
	case "reset":
		return term.ResetPalette()
	case "version", "-v":
		fmt.Printf("ViSeen %s\n", version)
		return nil
	case "help", "-h":
		printUsage()
		return nil
	default:
		if _, ok := lookupPreset(cmd); ok {
			return cmdApply(append([]string{cmd}, rest...))
		}
		return fmt.Errorf("unknown command %q (run 'ViSeen --help' to see available commands)", args[0])
	}
}

func cmdApply(args []string) error {
	syncFoot := false
	noGuard := isNoGuardEnv()
	var phraseParts []string
	for _, a := range args {
		if a == "--sync-foot" {
			syncFoot = true
			continue
		}
		if a == "--no-guard" {
			noGuard = true
			continue
		}
		if strings.HasPrefix(a, "-") {
			return fmt.Errorf("unknown flag %q for apply", a)
		}
		phraseParts = append(phraseParts, a)
	}
	if len(phraseParts) == 0 {
		return errors.New("usage: ViSeen --apply word1-word2-word3")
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
	if noGuard {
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
	noGuard := isNoGuardEnv()
	for _, a := range args {
		if a == "--no-guard" {
			noGuard = true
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
	if noGuard {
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
	fmt.Print(`ViSeen - Eye-safe terminal color configurator

SAFE TEMPLATES (evidence-based eye-strain reduction; apply immediately):
  ViSeen --paper                Daylight Paper — matte stone, zero white glare (5200K)
  ViSeen --sepia                Warm Parchment — book-paper light, 4000K blue filter
  ViSeen --sage                 Soft Sage — 555nm low-fatigue green-tinted paper
  ViSeen --slate                Elevated Slate — mid-dark charcoal, no near-black
  ViSeen --dusk                 Warm Charcoal — elevated evening dark (4200K)
  ViSeen --forest               Elevated Moss — muted pine dark, low chroma
  ViSeen --amber                Night Amber — elevated 2700K monochrome
  ViSeen --presets              Show all templates with colors and 3-word codes

CUSTOMIZE & STATUS:
  ViSeen --tune                 Interactive live tuner (1-7 presets, 0 unadjusted, BG/FG hue)
  ViSeen --apply word1-word2-word3   Apply a shared 3-word palette code
  ViSeen --current              Show your active palette and contrast ratio
  ViSeen --reset                Restore your terminal's original default colors

AUTO-APPLY ON SHELL STARTUP:
  ViSeen --install-hook         Automatically apply your palette in new terminals
  ViSeen --uninstall-hook       Stop auto-applying in new terminals

UNIVERSAL COLOR GUARD (blocks apps from hijacking your colors; ON by default):
  ViSeen --guard-status         Show which protections are currently ON or OFF
  ViSeen --guard-on             Turn all protections ON
  ViSeen --guard-off            Turn all protections OFF (allow raw app colors)
  ViSeen --guard-remap256-off   Disable 256-color remapping (use -on to re-enable)
  ViSeen --guard-truecolor-off  Allow raw 24-bit TrueColor apps (use -on to re-enable)
  ViSeen --guard-prompt-off     Stop re-applying on each prompt (use -on to re-enable)
  ViSeen --run COMMAND          Run a stubborn TrueColor app through live color filtering

EXPORT, UPDATE & UNINSTALL:
  ViSeen --export-windows-terminal   Print a Windows Terminal JSON color scheme
  ViSeen --export-alacritty          Print an Alacritty TOML color config
  ViSeen --export-foot               Print a foot INI color config
  ViSeen --export-wezterm            Print a WezTerm Lua color config
  ViSeen --update                    Download and install the latest ViSeen release
  ViSeen --uninstall                 Reset colors and remove hooks, config, and ViSeen
  ViSeen --version                   Show ViSeen version

Tip: Commands also work without leading "--" (for example: ViSeen dark, ViSeen tune).
`)
}
