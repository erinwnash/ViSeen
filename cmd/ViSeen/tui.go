package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/erinwnash/ViSeen/internal/codec"
	"github.com/erinwnash/ViSeen/internal/color"
	"github.com/erinwnash/ViSeen/internal/term"
	xterm "golang.org/x/term"
)

const numTUIControls = 6

func runTune(syncFoot bool) error {
	fd := int(os.Stdin.Fd())
	if !xterm.IsTerminal(fd) {
		return errors.New("ViSeen tune requires an interactive terminal (TTY)")
	}

	// Load existing state if present so Esc can revert cleanly.
	var origState codec.State
	hadOrig := false
	if phrase, err := loadSavedPhrase(); err == nil {
		if st, err := codec.Decode(phrase); err == nil {
			origState = st
			hadOrig = true
		}
	}
	cur := origState
	if !hadOrig {
		cur = codec.DefaultState()
	}

	oldState, err := xterm.MakeRaw(fd)
	if err != nil {
		return fmt.Errorf("failed to enter raw terminal mode: %w", err)
	}
	defer func() {
		_, _ = os.Stdout.WriteString("\x1b[?25h\x1b[?1049l")
		_ = xterm.Restore(fd, oldState)
	}()

	// Enter alternate screen buffer and hide cursor.
	_, _ = os.Stdout.WriteString("\x1b[?1049h\x1b[?25l")

	selected := 0
	buf := make([]byte, 16)

	applyOpts := loadGuardSettings().ApplyOptions()
	render := func() {
		pal := color.Generate(cur)
		_ = term.ApplyPaletteWithOptions(pal, applyOpts)
		phrase := codec.MustEncode(cur)
		_, _ = os.Stdout.Write(renderTUIFrame(cur, pal, phrase, selected))
	}

	render()

	for {
		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			break
		}
		key := parseKey(buf[:n])
		switch key {
		case keyUp:
			selected = (selected + numTUIControls - 1) % numTUIControls
		case keyDown:
			selected = (selected + 1) % numTUIControls
		case keyLeft:
			adjustState(&cur, selected, -1)
		case keyRight:
			adjustState(&cur, selected, +1)
		case keyTogglePolarity:
			if cur.BgLuminance <= 31 {
				cur.BgLuminance = 54
			} else {
				cur.BgLuminance = 8
			}
		case keyReset:
			cur = codec.DefaultState()
		case keyPreset1, keyPreset2, keyPreset3, keyPreset4, keyPreset5, keyPreset6, keyPreset7:
			idx := int(key - keyPreset1)
			if idx >= 0 && idx < len(Presets) {
				cur = Presets[idx].State
			}
		case keyEnter:
			phrase := codec.MustEncode(cur)
			path, err := savePhrase(phrase)
			if err != nil {
				return err
			}
			var footPath string
			if syncFoot {
				pal := color.Generate(cur)
				footPath, err = term.SyncFootConfig(pal, phrase)
				if err != nil {
					return err
				}
			}
			// Exit raw/alt-screen before printing final confirmation.
			_, _ = os.Stdout.WriteString("\x1b[?25h\x1b[?1049l")
			_ = xterm.Restore(fd, oldState)
			fmt.Printf("Saved %s -> %s\n", phrase, path)
			if footPath != "" {
				fmt.Printf("Synced foot config -> %s\n", footPath)
			}
			return nil
		case keyQuit:
			if hadOrig {
				_ = term.ApplyPalette(color.Generate(origState))
			} else {
				_ = term.ResetPalette()
			}
			return nil
		default:
			continue
		}
		render()
	}
	return nil
}

type tuiKey int

const (
	keyNone tuiKey = iota
	keyUp
	keyDown
	keyLeft
	keyRight
	keyEnter
	keyQuit
	keyTogglePolarity
	keyReset
	keyPreset1
	keyPreset2
	keyPreset3
	keyPreset4
	keyPreset5
	keyPreset6
	keyPreset7
)

func parseKey(b []byte) tuiKey {
	if len(b) == 0 {
		return keyNone
	}
	// Escape sequences (arrow keys)
	if len(b) >= 3 && b[0] == 0x1b && (b[1] == '[' || b[1] == 'O') {
		switch b[2] {
		case 'A':
			return keyUp
		case 'B':
			return keyDown
		case 'C':
			return keyRight
		case 'D':
			return keyLeft
		}
		return keyNone
	}
	switch b[0] {
	case 0x1b, 0x03, 'q', 'Q': // Esc, Ctrl-C, q
		return keyQuit
	case '\r', '\n':
		return keyEnter
	case 'k', 'K':
		return keyUp
	case 'j', 'J':
		return keyDown
	case 'h', 'H':
		return keyLeft
	case 'l', 'L':
		return keyRight
	case '\t', ' ':
		return keyTogglePolarity
	case 'r', 'R':
		return keyReset
	case '1':
		return keyPreset1
	case '2':
		return keyPreset2
	case '3':
		return keyPreset3
	case '4':
		return keyPreset4
	case '5':
		return keyPreset5
	case '6':
		return keyPreset6
	case '7':
		return keyPreset7
	}
	return keyNone
}

func adjustState(s *codec.State, row, delta int) {
	clampAdd := func(v uint8, maxVal uint8, d int) uint8 {
		n := int(v) + d
		if n < 0 {
			return 0
		}
		if n > int(maxVal) {
			return maxVal
		}
		return uint8(n)
	}
	switch row {
	case 0:
		s.BgLuminance = clampAdd(s.BgLuminance, codec.MaxBgLuminance, delta)
	case 1:
		s.Contrast = clampAdd(s.Contrast, codec.MaxContrast, delta)
	case 2:
		s.Warmth = clampAdd(s.Warmth, codec.MaxWarmth, delta)
	case 3:
		s.ChromaCap = clampAdd(s.ChromaCap, codec.MaxChromaCap, delta)
	case 4:
		// Wrap around themes smoothly
		n := (int(s.Palette) + delta + 32) % 32
		s.Palette = uint8(n)
	case 5:
		n := (int(s.CursorStyle) + delta + 4) % 4
		s.CursorStyle = codec.CursorStyle(n)
	}
}

func renderBar(val, maxVal, width int) string {
	filled := 0
	if maxVal > 0 {
		filled = (val * width) / maxVal
	}
	if filled < 0 {
		filled = 0
	}
	if filled > width {
		filled = width
	}
	return "[" + strings.Repeat("#", filled) + strings.Repeat("-", width-filled) + "]"
}

func renderTUIFrame(s codec.State, p color.Palette, phrase string, selected int) []byte {
	var b bytes.Buffer
	// Home cursor + clear screen
	b.WriteString("\x1b[H\x1b[2J")

	modeLabel := "DARK"
	if p.IsLight {
		modeLabel = "LIGHT"
	}
	wcagGrade := "AA"
	if p.ActualContrast >= 7.0 {
		wcagGrade = "AAA"
	}

	fmt.Fprintf(&b, "\x1b[1m ViSeen tune \x1b[0m  [%s]  WCAG \x1b[32m%.2f:1 (%s)\x1b[0m  Temp \x1b[33m%dK\x1b[0m\r\n",
		modeLabel, p.ActualContrast, wcagGrade, p.Kelvin)
	b.WriteString(" ----------------------------------------------------------------------\r\n")

	rows := [numTUIControls]struct {
		label string
		bar   string
		info  string
	}{
		{"Luminance", renderBar(int(s.BgLuminance), codec.MaxBgLuminance, 24), fmt.Sprintf("%2d/63 (%s)", s.BgLuminance, modeLabel)},
		{"Contrast ", renderBar(int(s.Contrast), codec.MaxContrast, 24), fmt.Sprintf("target %.1f:1 (actual %.2f:1)", p.TargetContrast, p.ActualContrast)},
		{"Warmth   ", renderBar(int(s.Warmth), codec.MaxWarmth, 24), fmt.Sprintf("%dK (blue filter %d/15)", p.Kelvin, s.Warmth)},
		{"Chroma   ", renderBar(int(s.ChromaCap), codec.MaxChromaCap, 24), fmt.Sprintf("C <= %.3f (%d/15)", color.ChromaCapValue(s.ChromaCap), s.ChromaCap)},
		{"Theme    ", renderBar(int(s.Palette), codec.MaxPalette, 24), fmt.Sprintf("%s (%d/31)", p.ThemeName, s.Palette)},
		{"Cursor   ", renderBar(int(s.CursorStyle), codec.MaxCursorStyle, 24), s.CursorStyle.String()},
	}

	for i, r := range rows {
		if i == selected {
			fmt.Fprintf(&b, " \x1b[1;36m>\x1b[0m \x1b[1m%s\x1b[0m %s  %s\r\n", r.label, r.bar, r.info)
		} else {
			fmt.Fprintf(&b, "   %s %s  %s\r\n", r.label, r.bar, r.info)
		}
	}

	b.WriteString("\r\n \x1b[1mPalette Swatches\x1b[0m  ")
	fmt.Fprintf(&b, "BG:%s  FG:%s  Cursor:%s\r\n", p.Background.Hex(), p.Foreground.Hex(), p.Cursor.Hex())

	b.WriteString("   Normal: ")
	for i := 0; i < 8; i++ {
		fmt.Fprintf(&b, "\x1b[%dm %d \x1b[0m ", 40+i, i)
	}
	b.WriteString("\r\n   Bright: ")
	for i := 0; i < 8; i++ {
		fmt.Fprintf(&b, "\x1b[%dm %X \x1b[0m ", 100+i, 8+i)
	}
	b.WriteString("\r\n")

	b.WriteString("\r\n \x1b[1mPreview\x1b[0m\r\n")
	b.WriteString("   \x1b[90m// Eye-safe readability check: comments, strings, keywords, errors\x1b[0m\r\n")
	b.WriteString("   \x1b[35mfunc\x1b[0m \x1b[34mapply\x1b[0m(phrase \x1b[36mstring\x1b[0m) \x1b[33merror\x1b[0m {\r\n")
	b.WriteString("       \x1b[35mif\x1b[0m ok := \x1b[32mverifyCRC8\x1b[0m(phrase); !ok { \x1b[35mreturn\x1b[0m \x1b[31mErrChecksum\x1b[0m }\r\n")
	b.WriteString("       \x1b[35mreturn\x1b[0m \x1b[32m\"The quick brown fox jumps over the lazy dog.\"\x1b[0m\r\n")
	b.WriteString("   }\r\n")

	b.WriteString("\r\n ----------------------------------------------------------------------\r\n")
	fmt.Fprintf(&b, " Phrase: \x1b[1;33m%s\x1b[0m\r\n", phrase)
	b.WriteString(" Keys:   \x1b[90mArrows/hjkl: adjust | 1-7: presets | Tab: light/dark | Enter: save | Esc/q: revert\x1b[0m\r\n")

	return b.Bytes()
}
