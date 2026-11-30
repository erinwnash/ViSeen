package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	hookMarker       = "viseen-init"
	legacyHookMarker = "eyesafe-init"
)

// detectShell inspects environment variables to determine the user's active shell.
func detectShell() string {
	if runtime.GOOS == "windows" {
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

func shellProfilePath(shellName, home string) (string, error) {
	switch shellName {
	case "bash":
		return filepath.Join(home, ".bashrc"), nil
	case "zsh":
		return filepath.Join(home, ".zshrc"), nil
	case "fish":
		return filepath.Join(home, ".config", "fish", "config.fish"), nil
	case "pwsh", "powershell":
		if runtime.GOOS == "windows" {
			return filepath.Join(home, "Documents", "PowerShell", "Microsoft.PowerShell_profile.ps1"), nil
		}
		return filepath.Join(home, ".config", "powershell", "Microsoft.PowerShell_profile.ps1"), nil
	default:
		return "", fmt.Errorf("unsupported shell %q (supported: bash, zsh, fish, pwsh, cmd)", shellName)
	}
}

func installHook(shellName string) (string, bool, error) {
	if shellName == "" {
		shellName = detectShell()
	}
	shellName = strings.ToLower(strings.TrimSpace(shellName))
	if shellName == "cmd" {
		return installCmdAutoRun()
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", false, err
	}
	path, err := shellProfilePath(shellName, home)
	if err != nil {
		return "", false, err
	}

	var snippet string
	switch shellName {
	case "bash", "zsh":
		snippet = "# viseen-init\ncommand -v ViSeen >/dev/null 2>&1 && ViSeen init\n"
	case "fish":
		snippet = "# viseen-init\nif type -q ViSeen; ViSeen init; end\n"
	case "pwsh", "powershell":
		snippet = "# viseen-init\nif (Get-Command ViSeen -ErrorAction SilentlyContinue) { ViSeen init }\n"
	}
	return appendHookFile(path, snippet)
}

func uninstallHook(shellName string) (string, bool, error) {
	if shellName == "" {
		shellName = detectShell()
	}
	shellName = strings.ToLower(strings.TrimSpace(shellName))
	if shellName == "cmd" {
		return uninstallCmdAutoRun()
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", false, err
	}
	path, err := shellProfilePath(shellName, home)
	if err != nil {
		return "", false, err
	}
	return removeHookFile(path)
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

// removeHookFile removes the # viseen-init (or legacy # eyesafe-init) marker and its command line.
// Returns (path, removed, err).
func removeHookFile(path string) (string, bool, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return path, false, nil
		}
		return path, false, err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return path, false, fmt.Errorf("refusing to modify symlinked profile: %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return path, false, err
	}
	text := string(data)
	if !strings.Contains(text, hookMarker) && !strings.Contains(text, legacyHookMarker) {
		return path, false, nil
	}

	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	skipNext := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "# "+hookMarker || trimmed == "# "+legacyHookMarker {
			skipNext = true
			continue
		}
		if skipNext {
			skipNext = false
			if strings.Contains(trimmed, "ViSeen init") || strings.Contains(trimmed, "eyesafe init") {
				continue
			}
		}
		out = append(out, line)
	}

	updated := strings.TrimRight(strings.Join(out, "\n"), "\n")
	if updated != "" {
		updated += "\n"
	}

	tmp := path + ".viseen.tmp"
	if err := os.WriteFile(tmp, []byte(updated), fi.Mode().Perm()); err != nil {
		return path, false, err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return path, false, err
	}
	return path, true, nil
}
