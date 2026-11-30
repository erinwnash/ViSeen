//go:build windows

package main

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

const cmdAutoRunSnippet = "where eyesafe >nul 2>&1 && eyesafe init"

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
	if strings.Contains(existing, "eyesafe init") {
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
