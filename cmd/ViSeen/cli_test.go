package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/erinwnash/ViSeen/internal/codec"
	"github.com/erinwnash/ViSeen/internal/color"
)

func TestExporters(t *testing.T) {
	st := codec.DefaultState()
	phrase := codec.MustEncode(st)
	p := color.Generate(st)

	// Windows Terminal must be valid JSON.
	wt, err := exportPalette("windows-terminal", p, phrase)
	if err != nil {
		t.Fatalf("export windows-terminal: %v", err)
	}
	var parsed map[string]string
	if err := json.Unmarshal([]byte(wt), &parsed); err != nil {
		t.Fatalf("windows-terminal export is not valid JSON: %v\n%s", err, wt)
	}
	if parsed["background"] != p.Background.Hex() {
		t.Fatalf("windows-terminal background = %q, want %q", parsed["background"], p.Background.Hex())
	}

	for _, format := range []string{"foot", "alacritty", "wezterm"} {
		out, err := exportPalette(format, p, phrase)
		if err != nil {
			t.Fatalf("export %s: %v", format, err)
		}
		if len(out) == 0 {
			t.Fatalf("export %s returned empty output", format)
		}
	}

	if _, err := exportPalette("invalid-format", p, phrase); err == nil {
		t.Fatal("expected error for unsupported export format")
	}
}

func TestAppendAndRemoveHookFile(t *testing.T) {
	dir := t.TempDir()
	profile := filepath.Join(dir, ".bashrc")
	if err := os.WriteFile(profile, []byte("export PATH=$PATH:/usr/local/bin\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	snippet := "# viseen-init\ncommand -v ViSeen >/dev/null 2>&1 && ViSeen init\n"

	_, already, err := appendHookFile(profile, snippet)
	if err != nil || already {
		t.Fatalf("first install: already=%v err=%v", already, err)
	}

	_, already, err = appendHookFile(profile, snippet)
	if err != nil || !already {
		t.Fatalf("second install should be idempotent: already=%v err=%v", already, err)
	}

	content, err := os.ReadFile(profile)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(content), hookMarker) != 1 {
		t.Fatalf("expected hookMarker once, got:\n%s", string(content))
	}

	// Now remove hook and ensure original profile content is preserved.
	_, removed, err := removeHookFile(profile)
	if err != nil || !removed {
		t.Fatalf("removeHookFile: removed=%v err=%v", removed, err)
	}
	after, err := os.ReadFile(profile)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(after), hookMarker) || strings.Contains(string(after), "ViSeen init") {
		t.Fatalf("hook was not removed:\n%s", string(after))
	}
	if !strings.Contains(string(after), "export PATH=$PATH:/usr/local/bin") {
		t.Fatalf("original profile line was lost:\n%s", string(after))
	}
}

func TestConfigSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)

	phrase := codec.MustEncode(codec.DefaultState())
	if _, err := savePhrase(phrase); err != nil {
		t.Fatalf("savePhrase: %v", err)
	}
	got, err := loadSavedPhrase()
	if err != nil {
		t.Fatalf("loadSavedPhrase: %v", err)
	}
	if got != phrase {
		t.Fatalf("loadSavedPhrase = %q, want %q", got, phrase)
	}
}

func TestTUIRenderAndAdjustState(t *testing.T) {
	st := codec.DefaultState()
	adjustState(&st, 0, -100)
	if st.BgLuminance != 0 {
		t.Fatalf("expected BgLuminance clamped to 0, got %d", st.BgLuminance)
	}
	adjustState(&st, 0, 100)
	if st.BgLuminance != codec.MaxBgLuminance {
		t.Fatalf("expected BgLuminance clamped to %d, got %d", codec.MaxBgLuminance, st.BgLuminance)
	}
	q := VisionQuotes[0]
	frame := renderTUIFrame(st, color.Generate(st), codec.MustEncode(st), 0, q, false)
	if !strings.Contains(string(frame), "ViSeen tune") {
		t.Fatal("rendered TUI frame missing header")
	}
	if !strings.Contains(string(frame), q.Author) {
		t.Fatal("rendered TUI frame missing vision quote attribution")
	}
	unadj := renderTUIFrame(st, color.Generate(st), "(unadjusted)", 0, q, true)
	if !strings.Contains(string(unadj), "UNADJUSTED") {
		t.Fatal("unadjusted TUI frame missing indicator")
	}
	if parseKey([]byte{'0'}) != keyPreset0 {
		t.Fatal("key '0' should map to keyPreset0")
	}
}

func TestVisionQuotesDictionary(t *testing.T) {
	if len(VisionQuotes) < 20 {
		t.Fatalf("expected at least 20 vision quotes, got %d", len(VisionQuotes))
	}
	for i, q := range VisionQuotes {
		if strings.TrimSpace(q.Text) == "" || strings.TrimSpace(q.Author) == "" {
			t.Fatalf("quote %d has empty text or author", i)
		}
		lines := wrapText(q.Text, 66)
		if len(lines) == 0 {
			t.Fatalf("quote %d wrapped to 0 lines", i)
		}
	}
	if randomVisionQuote().Text == "" {
		t.Fatal("randomVisionQuote returned empty quote")
	}
}

func TestGuardSettingsDefaultAndToggle(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("VISEEN_NO_GUARD", "")

	g := loadGuardSettings()
	if !g.Remap256 || !g.SuppressTrueColor || !g.PromptGuard {
		t.Fatalf("expected all guards ON by default, got %+v", g)
	}

	if err := setGuardFlag(flagNoRemap256, false); err != nil {
		t.Fatal(err)
	}
	g = loadGuardSettings()
	if g.Remap256 || !g.SuppressTrueColor || !g.PromptGuard {
		t.Fatalf("expected only Remap256 OFF, got %+v", g)
	}

	// VISEEN_NO_GUARD=1 overrides all guards OFF without modifying files.
	t.Setenv("VISEEN_NO_GUARD", "1")
	g = loadGuardSettings()
	if g.Remap256 || g.SuppressTrueColor || g.PromptGuard {
		t.Fatalf("expected VISEEN_NO_GUARD=1 to disable all guards, got %+v", g)
	}
}

func TestRemoveMultiLineHookBlock(t *testing.T) {
	dir := t.TempDir()
	profile := filepath.Join(dir, ".bashrc")
	block := "# viseen-init-begin\nfoo\nbar\n# viseen-init-end\n"
	if err := os.WriteFile(profile, []byte("keep-top\n"+block+"keep-bottom\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, removed, err := removeHookFile(profile)
	if err != nil || !removed {
		t.Fatalf("removeHookFile: removed=%v err=%v", removed, err)
	}
	after, _ := os.ReadFile(profile)
	s := string(after)
	if strings.Contains(s, "viseen-init") || strings.Contains(s, "foo") {
		t.Fatalf("block not removed:\n%s", s)
	}
	if !strings.Contains(s, "keep-top") || !strings.Contains(s, "keep-bottom") {
		t.Fatalf("surrounding lines lost:\n%s", s)
	}
}

func TestPresetsValidAndWCAGCompliant(t *testing.T) {
	if len(Presets) != 7 {
		t.Fatalf("expected 7 presets, got %d", len(Presets))
	}
	for _, pr := range Presets {
		if _, ok := lookupPreset(pr.Name); !ok {
			t.Fatalf("lookupPreset(%q) failed", pr.Name)
		}
		if err := pr.State.Validate(); err != nil {
			t.Fatalf("preset %q invalid state: %v", pr.Name, err)
		}
		pal := color.Generate(pr.State)
		if pal.ActualContrast < 7.0 {
			t.Fatalf("preset %q contrast %.2f < 7.0 (WCAG AAA)", pr.Name, pal.ActualContrast)
		}
	}
}
