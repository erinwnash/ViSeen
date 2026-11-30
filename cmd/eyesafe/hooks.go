package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const hookMarker = "eyesafe-init"

// detectShell inspects environment variables to determine the user's active shell.
func detectShell() string {
	if runtime.GOOS == "windows" {
		// PowerShell sets PSModulePath with PowerShell-specific paths or WT/pwsh env.
		if os.Getenv("PSModulePath") != "" && os.Getenv("PROMPT") == "" {
			return "pwsh"
		}
		if strings.Contains(strings.ToLower(os.Getenv("ComSpec")), "cmd.exe") && os.Getenv("PROMPT") != "" {
			return "cmd"
		}
		return "pwsh"
	}
	sh := filepath.Base(os.Getenv("SHELL"))
	switch sh {
	case "bash", "zsh", "fish":
		return sh
	default:
		return "bash"
	}
}

func installHook(shellName string) (string, bool, error) {
	if shellName == "" {
		shellName = detectShell()
	}
	shellName = strings.ToLower(strings.TrimSpace(shellName))

	home, err := os.UserHomeDir()
	if err != nil {
		return "", false, err
	}

	switch shellName {
	case "bash":
		return appendHookFile(
			filepath.Join(home, ".bashrc"),
			"# eyesafe-init\ncommand -v eyesafe >/dev/null 2>&1 && eyesafe init\n",
		)
	case "zsh":
		return appendHookFile(
			filepath.Join(home, ".zshrc"),
			"# eyesafe-init\ncommand -v eyesafe >/dev/null 2>&1 && eyesafe init\n",
		)
	case "fish":
		return appendHookFile(
			filepath.Join(home, ".config", "fish", "config.fish"),
			"# eyesafe-init\nif type -q eyesafe; eyesafe init; end\n",
		)
	case "pwsh", "powershell":
		var profile string
		if runtime.GOOS == "windows" {
			profile = filepath.Join(home, "Documents", "PowerShell", "Microsoft.PowerShell_profile.ps1")
		} else {
			profile = filepath.Join(home, ".config", "powershell", "Microsoft.PowerShell_profile.ps1")
		}
		return appendHookFile(
			profile,
			"# eyesafe-init\nif (Get-Command eyesafe -ErrorAction SilentlyContinue) { eyesafe init }\n",
		)
	case "cmd":
		return installCmdAutoRun()
	default:
		return "", false, fmt.Errorf("unsupported shell %q (supported: bash, zsh, fish, pwsh, cmd)", shellName)
	}
}

// appendHookFile safely and idempotently appends a hardcoded hook snippet to a shell profile.
// Returns (path, alreadyInstalled, err).
func appendHookFile(path, snippet string) (string, bool, error) {
	if fi, err := os.Lstat(path); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			return path, false, fmt.Errorf("refusing to modify symlinked profile: %s", path)
		}
		existing, err := os.ReadFile(path)
		if err != nil {
			return path, false, err
		}
		if strings.Contains(string(existing), hookMarker) {
			return path, true, nil
		}
	} else if !os.IsNotExist(err) {
		return path, false, err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return path, false, err
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return path, false, err
	}
	defer f.Close()

	if _, err := f.WriteString("\n" + snippet); err != nil {
		return path, false, err
	}
	return path, false, nil
}
