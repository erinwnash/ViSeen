//go:build !windows

package main

import "errors"

func installCmdAutoRun() (string, bool, error) {
	return "", false, errors.New("cmd AutoRun hook is only supported on Windows")
}

func uninstallCmdAutoRun() (string, bool, error) {
	return "", false, nil
}

func windowsDocumentsDir(home string) string {
	return home
}
