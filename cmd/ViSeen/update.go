package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	defaultRepo     = "erinwnash/ViSeen"
	maxBinaryBytes  = 25 * 1024 * 1024 // 25 MB hard safety cap
	maxSumsBytes    = 64 * 1024        // 64 KB cap for checksums.txt
	updateHTTPDelay = 20 * time.Second
)

// cleanupOldBinary removes any leftover .old binary from a previous Windows self-update.
func cleanupOldBinary() {
	if runtime.GOOS != "windows" {
		return
	}
	if exe, err := os.Executable(); err == nil {
		_ = os.Remove(exe + ".old")
	}
}

// cmdUpdate downloads the latest release binary from GitHub, verifies its SHA256
// checksum against checksums.txt, and atomically replaces the current executable.
func cmdUpdate() error {
	repo := strings.TrimSpace(os.Getenv("VISEEN_REPO"))
	if repo == "" {
		repo = defaultRepo
	}

	asset := fmt.Sprintf("ViSeen-%s-%s", runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		asset += ".exe"
	}

	baseURL := fmt.Sprintf("https://github.com/%s/releases/latest/download", repo)
	client := &http.Client{Timeout: updateHTTPDelay}

	fmt.Printf("Checking latest release for %s...\n", asset)
	expectedHash, err := fetchExpectedSHA256(client, baseURL+"/checksums.txt", asset)
	if err != nil {
		return fmt.Errorf("failed to fetch release checksums: %w", err)
	}

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("cannot locate current executable: %w", err)
	}
	if resolved, rerr := filepath.EvalSymlinks(exePath); rerr == nil {
		exePath = resolved
	}

	// Skip download if current binary already matches the latest release checksum.
	if curHash, herr := fileSHA256(exePath); herr == nil && curHash == expectedHash {
		fmt.Printf("ViSeen is already up to date (%s).\n", version)
		return nil
	}

	fmt.Printf("Downloading %s...\n", asset)
	tmpPath := exePath + ".new"
	if err := downloadAndVerify(client, baseURL+"/"+asset, tmpPath, expectedHash); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	if runtime.GOOS == "windows" {
		oldPath := exePath + ".old"
		_ = os.Remove(oldPath)
		if err := os.Rename(exePath, oldPath); err != nil {
			_ = os.Remove(tmpPath)
			return fmt.Errorf("failed to swap executable: %w", err)
		}
		if err := os.Rename(tmpPath, exePath); err != nil {
			_ = os.Rename(oldPath, exePath)
			_ = os.Remove(tmpPath)
			return fmt.Errorf("failed to install updated binary: %w", err)
		}
	} else {
		if err := os.Chmod(tmpPath, 0o755); err != nil {
			_ = os.Remove(tmpPath)
			return err
		}
		if err := os.Rename(tmpPath, exePath); err != nil {
			_ = os.Remove(tmpPath)
			return fmt.Errorf("failed to replace executable: %w", err)
		}
	}

	fmt.Printf("Updated ViSeen successfully (SHA256 verified: %s).\n", expectedHash[:12])
	return nil
}

func fetchExpectedSHA256(client *http.Client, url, asset string) (string, error) {
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
	}
	scanner := bufio.NewScanner(io.LimitReader(resp.Body, maxSumsBytes))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 2 && fields[1] == asset {
			hash := strings.ToLower(fields[0])
			if len(hash) != 64 {
				return "", errors.New("malformed SHA256 hash in checksums.txt")
			}
			return hash, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("asset %q not found in checksums.txt", asset)
}

func downloadAndVerify(client *http.Client, url, dstPath, expectedHash string) error {
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: HTTP %d", resp.StatusCode)
	}

	f, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}

	h := sha256.New()
	limited := io.LimitReader(resp.Body, maxBinaryBytes+1)
	n, copyErr := io.Copy(io.MultiWriter(f, h), limited)
	closeErr := f.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if n > maxBinaryBytes {
		return errors.New("downloaded binary exceeds maximum allowed size")
	}

	actualHash := hex.EncodeToString(h.Sum(nil))
	if actualHash != expectedHash {
		return fmt.Errorf("SHA256 mismatch: expected %s, got %s", expectedHash, actualHash)
	}
	return nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
