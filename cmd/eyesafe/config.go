package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/erinwnash/ViSeen/internal/codec"
)

const maxConfigBytes = 128

// configPath returns ~/.config/eyesafe/current (POSIX) or %APPDATA%\eyesafe\current (Windows).
func configPath() (string, error) {
	if runtime.GOOS == "windows" {
		if appdata := os.Getenv("APPDATA"); appdata != "" {
			return filepath.Join(appdata, "eyesafe", "current"), nil
		}
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "eyesafe", "current"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "eyesafe", "current"), nil
}

// loadSavedPhrase reads and validates the saved 3-word phrase.
// Returns ("", os.ErrNotExist) if no phrase has been saved yet.
func loadSavedPhrase() (string, error) {
	path, err := configPath()
	if err != nil {
		return "", err
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	// Bound read size strictly to prevent pathological memory usage.
	data, err := io.ReadAll(io.LimitReader(f, maxConfigBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxConfigBytes {
		return "", errors.New("config file exceeds maximum expected size")
	}
	phrase := strings.TrimSpace(string(data))
	if _, err := codec.Decode(phrase); err != nil {
		return "", fmt.Errorf("invalid saved phrase in %s: %w", path, err)
	}
	return phrase, nil
}

// savePhrase validates and atomically writes the 3-word phrase with restrictive permissions.
func savePhrase(phrase string) (string, error) {
	if _, err := codec.Decode(phrase); err != nil {
		return "", err
	}
	path, err := configPath()
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	// Refuse to overwrite a symlink to prevent symlink-following attacks.
	if fi, err := os.Lstat(path); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("refusing to write through symlink: %s", path)
		}
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(phrase+"\n"), 0o600); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return path, nil
}
