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

const numTUIControls = 8

func runTune(syncFoot bool) error {
	fd := int(os.Stdin.Fd())
	if !xterm.IsTerminal(fd) {
		return errors.New("ViSeen --tune requires an interactive terminal (TTY)")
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
	unadjusted := false
	buf := make([]byte, 16)
	quote := randomVisionQuote()
	applyOpts := loadGuardSettings().ApplyOptions()

	render := func() {
		if unadjusted {
			_ = term.ResetPalette()
			_, _ = os.Stdout.Write(renderTUIFrame(cur, color.Generate(cur), "(unadjusted terminal default)", selected, quote, true))
			return
		}
		pal := color.Generate(cur)
		_ = term.ApplyPaletteWithOptions(pal, applyOpts)
		phrase := codec.MustEncode(cur)
		_, _ = os.Stdout.Write(renderTUIFrame(cur, pal, phrase, selected, quote, false))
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
			unadjusted = false
			adjustState(&cur, selected, -1)
		case keyRight:
			unadjusted = false
			adjustState(&cur, selected, +1)
		case keyTogglePolarity:
			unadjusted = false
			if cur.BgLuminance <= 15 {
				cur.BgLuminance = 18
			} else {
				cur.BgLuminance = 5
			}
		case keyReset:
			unadjusted = false
			cur = codec.DefaultState()
		case keyPreset0:
			unadjusted = true
		case keyPreset1, keyPreset2, keyPreset3, keyPreset4, keyPreset5, keyPreset6, keyPreset7:
			idx := int(key - keyPreset1)
			if idx >= 0 && idx < len(Presets) {
				unadjusted = false
				cur = Presets[idx].State
			}
		case keyEnter:
			_, _ = os.Stdout.WriteString("\x1b[?25h\x1b[?1049l")
			_ = xterm.Restore(fd, oldState)
			if unadjusted {
				_ = term.ResetPalette()
				if p, err := configPath(); err == nil {
					_ = os.Remove(p)
				}
				fmt.Println("Restored unadjusted terminal default colors.")
				return nil
			}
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
			fmt.Printf("Saved %s -> %s\n", phrase, path)
			if footPath != "" {
				fmt.Printf("Synced foot config -> %s\n", footPath)
			}
			return nil
		case keyQuit:
			if hadOrig {
				_ = term.ApplyPaletteWithOptions(color.Generate(origState), applyOpts)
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
	keyPreset0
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
	case '0':
		return keyPreset0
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
		n := (int(s.Palette) + delta + 16) % 16
		s.Palette = uint8(n)
		// Switching base theme resets custom BG/FG hue rotations cleanly.
		s.BgHueOffset = 0
		s.FgHueOffset = 0
	case 5:
		n := (int(s.BgHueOffset) + delta + 32) % 32
		s.BgHueOffset = uint8(n)
	case 6:
		n := (int(s.FgHueOffset) + delta + 32) % 32
		s.FgHueOffset = uint8(n)
	case 7:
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

func renderTUIFrame(s codec.State, p color.Palette, phrase string, selected int, quote VisionQuote, unadjusted bool) []byte {
	var b bytes.Buffer
	b.WriteString("\x1b[H\x1b[2J")

	if unadjusted {
		b.WriteString("\x1b[1m ViSeen tune \x1b[0m  [UNADJUSTED TERMINAL DEFAULT]\r\n")
	} else {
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
	}
	b.WriteString(" ----------------------------------------------------------------------\r\n")

	modeWord := "DARK"
	if p.IsLight {
		modeWord = "LIGHT"
	}
	bgHueInfo := fmt.Sprintf("%3.0f deg (theme)", p.BgHueDegrees)
	if s.BgHueOffset != 0 {
		bgHueInfo = fmt.Sprintf("%3.0f deg (+%.0f deg)", p.BgHueDegrees, float64(s.BgHueOffset)*11.25)
	}
	fgHueInfo := fmt.Sprintf("%3.0f deg (theme)", p.FgHueDegrees)
	if s.FgHueOffset != 0 {
		fgHueInfo = fmt.Sprintf("%3.0f deg (+%.0f deg)", p.FgHueDegrees, float64(s.FgHueOffset)*11.25)
	}

	rows := [numTUIControls]struct {
		label string
		bar   string
		info  string
	}{
		{"Luminance", renderBar(int(s.BgLuminance), codec.MaxBgLuminance, 22), fmt.Sprintf("%2d/31 (%s)", s.BgLuminance, modeWord)},
		{"Contrast ", renderBar(int(s.Contrast), codec.MaxContrast, 22), fmt.Sprintf("target %.1f:1 (actual %.2f:1)", p.TargetContrast, p.ActualContrast)},
		{"Warmth   ", renderBar(int(s.Warmth), codec.MaxWarmth, 22), fmt.Sprintf("%dK (blue filter %d/15)", p.Kelvin, s.Warmth)},
		{"Chroma   ", renderBar(int(s.ChromaCap), codec.MaxChromaCap, 22), fmt.Sprintf("C <= %.3f (%d/7)", color.ChromaCapValue(s.ChromaCap), s.ChromaCap)},
		{"Theme    ", renderBar(int(s.Palette), codec.MaxPalette, 22), fmt.Sprintf("%s (%d/15)", p.ThemeName, s.Palette)},
		{"BG Hue   ", renderBar(int(s.BgHueOffset), codec.MaxBgHueOffset, 22), bgHueInfo},
		{"FG Hue   ", renderBar(int(s.FgHueOffset), codec.MaxFgHueOffset, 22), fgHueInfo},
		{"Cursor   ", renderBar(int(s.CursorStyle), codec.MaxCursorStyle, 22), s.CursorStyle.String() + " (matches text)"},
	}

	for i, r := range rows {
		if i == selected {
			fmt.Fprintf(&b, " \x1b[1;36m>\x1b[0m \x1b[1m%s\x1b[0m %s  %s\r\n", r.label, r.bar, r.info)
		} else {
			fmt.Fprintf(&b, "   %s %s  %s\r\n", r.label, r.bar, r.info)
		}
	}

	b.WriteString("\r\n \x1b[1mSwatches\x1b[0m  ")
	fmt.Fprintf(&b, "BG:%s  FG/Cursor:%s\r\n", p.Background.Hex(), p.Foreground.Hex())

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
	for _, line := range wrapText("\""+quote.Text+"\"", 66) {
		fmt.Fprintf(&b, "   %s\r\n", line)
	}
	fmt.Fprintf(&b, "   \x1b[90m-- %s\x1b[0m\r\n", quote.Author)

	b.WriteString("\r\n ----------------------------------------------------------------------\r\n")
	fmt.Fprintf(&b, " Phrase: \x1b[1;33m%s\x1b[0m\r\n", phrase)
	b.WriteString(" Keys:   \x1b[90mArrows/hjkl: adjust | 1-7: presets | 0: unadjusted | Enter: save | Esc: revert\x1b[0m\r\n")

	return b.Bytes()
}
