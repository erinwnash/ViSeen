//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// windowsDocumentsDir resolves the user's real Documents folder (including OneDrive
// Known Folder Move redirection) from the Windows User Shell Folders registry key.
func windowsDocumentsDir(home string) string {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Explorer\User Shell Folders`, registry.QUERY_VALUE)
	if err == nil {
		defer k.Close()
		if val, _, err := k.GetStringValue("Personal"); err == nil && strings.TrimSpace(val) != "" {
			expanded := os.Expand(val, func(name string) string { return os.Getenv(name) })
			// Handle %USERPROFILE% style Windows env expansion too.
			if strings.Contains(val, "%") {
				expanded = strings.ReplaceAll(val, "%USERPROFILE%", home)
				if od := os.Getenv("OneDrive"); od != "" {
					expanded = strings.ReplaceAll(expanded, "%OneDrive%", od)
				}
			}
			if !strings.Contains(expanded, "%") && filepath.IsAbs(expanded) {
				return expanded
			}
		}
	}
	return filepath.Join(home, "Documents")
}

const (
	cmdAutoRunSnippet       = "where ViSeen >nul 2>&1 && ViSeen init"
	legacyCmdAutoRunSnippet = "where eyesafe >nul 2>&1 && eyesafe init"
)

func installCmdAutoRun() (string, bool, error) {
	const keyPath = `Software\Microsoft\Command Processor`
	k, _, err := registry.CreateKey(registry.CURRENT_USER, keyPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return keyPath, false, err
	}
	defer k.Close()

	existing, _, err := k.GetStringValue("AutoRun")
	if err != nil && err != registry.ErrNotExist {
		return keyPath, false, err
	}
	if strings.Contains(existing, "ViSeen init") {
		return `HKCU\` + keyPath + `\AutoRun`, true, nil
	}

	var updated string
	if strings.TrimSpace(existing) == "" {
		updated = cmdAutoRunSnippet
	} else {
		updated = existing + " & " + cmdAutoRunSnippet
	}

	if err := k.SetStringValue("AutoRun", updated); err != nil {
		return keyPath, false, err
	}
	return `HKCU\` + keyPath + `\AutoRun`, false, nil
}

func uninstallCmdAutoRun() (string, bool, error) {
	const keyPath = `Software\Microsoft\Command Processor`
	display := `HKCU\` + keyPath + `\AutoRun`
	k, err := registry.OpenKey(registry.CURRENT_USER, keyPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		if err == registry.ErrNotExist {
			return display, false, nil
		}
		return display, false, err
	}
	defer k.Close()

	existing, _, err := k.GetStringValue("AutoRun")
	if err != nil {
		if err == registry.ErrNotExist {
			return display, false, nil
		}
		return display, false, err
	}
	if !strings.Contains(existing, "ViSeen init") && !strings.Contains(existing, "eyesafe init") {
		return display, false, nil
	}

	cleaned := existing
	for _, snip := range []string{cmdAutoRunSnippet, legacyCmdAutoRunSnippet} {
		cleaned = strings.ReplaceAll(cleaned, " & "+snip, "")
		cleaned = strings.ReplaceAll(cleaned, snip+" & ", "")
		cleaned = strings.ReplaceAll(cleaned, snip, "")
	}
	cleaned = strings.TrimSpace(cleaned)

	if cleaned == "" {
		if err := k.DeleteValue("AutoRun"); err != nil {
			return display, false, err
		}
	} else {
		if err := k.SetStringValue("AutoRun", cleaned); err != nil {
			return display, false, err
		}
	}
	return display, true, nil
}
