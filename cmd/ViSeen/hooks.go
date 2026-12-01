package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	hookBlockBegin   = "# viseen-init-begin"
	hookBlockEnd     = "# viseen-init-end"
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

func shellProfilePaths(shellName, home string) ([]string, error) {
	switch shellName {
	case "bash":
		return []string{filepath.Join(home, ".bashrc")}, nil
	case "zsh":
		return []string{filepath.Join(home, ".zshrc")}, nil
	case "fish":
		return []string{filepath.Join(home, ".config", "fish", "config.fish")}, nil
	case "pwsh", "powershell":
		if runtime.GOOS == "windows" {
			docs := windowsDocumentsDir(home)
			// Install to BOTH Windows PowerShell 5.1 (WindowsPowerShell) and PowerShell 7+ (PowerShell).
			return []string{
				filepath.Join(docs, "WindowsPowerShell", "Microsoft.PowerShell_profile.ps1"),
				filepath.Join(docs, "PowerShell", "Microsoft.PowerShell_profile.ps1"),
			}, nil
		}
		return []string{filepath.Join(home, ".config", "powershell", "Microsoft.PowerShell_profile.ps1")}, nil
	default:
		return nil, fmt.Errorf("unsupported shell %q (supported: bash, zsh, fish, pwsh, cmd)", shellName)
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
	paths, err := shellProfilePaths(shellName, home)
	if err != nil {
		return "", false, err
	}

	// Static, eval-free snippets that check opt-out flag files so users can toggle
	// TrueColor suppression or prompt re-enforcement dynamically via "ViSeen --guard-*".
	var snippet string
	switch shellName {
	case "bash":
		snippet = `# viseen-init-begin
if command -v ViSeen >/dev/null 2>&1; then
  [ ! -f "${XDG_CONFIG_HOME:-$HOME/.config}/viseen/no-truecolor-suppress" ] && unset COLORTERM
  ViSeen init
  _viseen_prompt() { [ ! -f "${XDG_CONFIG_HOME:-$HOME/.config}/viseen/no-prompt-guard" ] && ViSeen init; }
  case ";${PROMPT_COMMAND:-};" in *";_viseen_prompt;"*) ;; *) PROMPT_COMMAND="_viseen_prompt${PROMPT_COMMAND:+;$PROMPT_COMMAND}" ;; esac
fi
# viseen-init-end
`
	case "zsh":
		snippet = `# viseen-init-begin
if command -v ViSeen >/dev/null 2>&1; then
  [ ! -f "${XDG_CONFIG_HOME:-$HOME/.config}/viseen/no-truecolor-suppress" ] && unset COLORTERM
  ViSeen init
  _viseen_precmd() { [ ! -f "${XDG_CONFIG_HOME:-$HOME/.config}/viseen/no-prompt-guard" ] && ViSeen init; }
  precmd_functions+=(_viseen_precmd)
fi
# viseen-init-end
`
	case "fish":
		snippet = `# viseen-init-begin
if type -q ViSeen
  set -l _vc (set -q XDG_CONFIG_HOME; and echo $XDG_CONFIG_HOME; or echo $HOME/.config)/viseen
  if not test -f "$_vc/no-truecolor-suppress"; set -e COLORTERM; end
  ViSeen init
  function _viseen_prompt --on-event fish_prompt
    set -l _vc (set -q XDG_CONFIG_HOME; and echo $XDG_CONFIG_HOME; or echo $HOME/.config)/viseen
    if not test -f "$_vc/no-prompt-guard"; ViSeen init; end
  end
end
# viseen-init-end
`
	case "pwsh", "powershell":
		snippet = `# viseen-init-begin
if (Get-Command ViSeen -ErrorAction SilentlyContinue) {
  $_vc = Join-Path $env:APPDATA "viseen"
  if (-not (Test-Path (Join-Path $_vc "no-truecolor-suppress"))) { Remove-Item Env:COLORTERM -ErrorAction SilentlyContinue }
  ViSeen init
  if (-not (Get-Variable -Name _viseen_orig_prompt -ErrorAction SilentlyContinue)) {
    $global:_viseen_orig_prompt = $function:prompt
    function global:prompt {
      if (-not (Test-Path (Join-Path $env:APPDATA "viseen\no-prompt-guard"))) { ViSeen init }
      & $global:_viseen_orig_prompt
    }
  }
}
# viseen-init-end
`
	}

	allAlready := true
	installed := make([]string, 0, len(paths))
	for _, p := range paths {
		target, already, err := appendHookFile(p, snippet)
		if err != nil {
			return target, false, err
		}
		if !already {
			allAlready = false
		}
		installed = append(installed, target)
	}
	return strings.Join(installed, ", "), allAlready, nil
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
	paths, err := shellProfilePaths(shellName, home)
	if err != nil {
		return "", false, err
	}

	anyRemoved := false
	var removedPaths []string
	for _, p := range paths {
		target, removed, err := removeHookFile(p)
		if err != nil {
			return target, false, err
		}
		if removed {
			anyRemoved = true
			removedPaths = append(removedPaths, target)
		}
	}
	if len(removedPaths) == 0 {
		return strings.Join(paths, ", "), false, nil
	}
	return strings.Join(removedPaths, ", "), anyRemoved, nil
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
		if strings.Contains(string(existing), hookBlockBegin) || strings.Contains(string(existing), hookMarker) {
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

// removeHookFile removes the # viseen-init-begin..end block (and any legacy single-line
// # viseen-init / # eyesafe-init hook). Returns (path, removed, err).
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
	if !strings.Contains(text, hookBlockBegin) && !strings.Contains(text, hookMarker) && !strings.Contains(text, legacyHookMarker) {
		return path, false, nil
	}

	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	inBlock := false
	skipNext := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == hookBlockBegin {
			inBlock = true
			continue
		}
		if inBlock {
			if trimmed == hookBlockEnd {
				inBlock = false
			}
			continue
		}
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
