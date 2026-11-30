package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/erinwnash/ViSeen/internal/term"
)

// cmdUninstall resets terminal colors, removes all shell hooks, deletes config
// directories, and removes the installed ViSeen binary.
func cmdUninstall() error {
	_ = term.ResetPalette()

	shells := []string{"bash", "zsh", "fish", "pwsh"}
	if runtime.GOOS == "windows" {
		shells = append(shells, "cmd")
	}
	for _, sh := range shells {
		if target, removed, err := uninstallHook(sh); err == nil && removed {
			fmt.Printf("Removed hook from %s\n", target)
		}
	}

	// Remove config directories (current + legacy eyesafe if present).
	if cfgPath, err := configPath(); err == nil {
		cfgDir := filepath.Dir(cfgPath)
		if _, statErr := os.Stat(cfgDir); statErr == nil {
			if err := os.RemoveAll(cfgDir); err == nil {
				fmt.Printf("Removed config %s\n", cfgDir)
			}
		}
		legacyDir := filepath.Join(filepath.Dir(cfgDir), "eyesafe")
		if _, statErr := os.Stat(legacyDir); statErr == nil {
			if err := os.RemoveAll(legacyDir); err == nil {
				fmt.Printf("Removed legacy config %s\n", legacyDir)
			}
		}
	}

	// Remove synced foot configs if present.
	if home, err := os.UserHomeDir(); err == nil {
		for _, name := range []string{"viseen.ini", "eyesafe.ini"} {
			p := filepath.Join(home, ".config", "foot", name)
			if err := os.Remove(p); err == nil {
				fmt.Printf("Removed %s\n", p)
			}
		}
	}

	// Remove executable.
	exe, err := os.Executable()
	if err != nil {
		fmt.Println("ViSeen hooks and config removed.")
		return nil
	}
	if resolved, rerr := filepath.EvalSymlinks(exe); rerr == nil {
		exe = resolved
	}

	if runtime.GOOS == "windows" {
		// Windows locks running executables; schedule deletion right after this process exits.
		cmd := exec.Command("cmd", "/C", "ping", "127.0.0.1", "-n", "2", ">nul", "&", "del", "/F", "/Q", exe)
		if startErr := cmd.Start(); startErr == nil {
			fmt.Printf("Scheduled removal of %s\n", exe)
		} else {
			fmt.Printf("Could not auto-remove %s (delete it manually)\n", exe)
		}
	} else {
		if err := os.Remove(exe); err == nil {
			fmt.Printf("Removed binary %s\n", exe)
		} else {
			fmt.Printf("Could not remove %s: %v\n", exe, err)
		}
	}

	fmt.Println("ViSeen uninstalled.")
	return nil
}
