package term

import (
	"bytes"
	"fmt"
	"os"

	"github.com/erinwnash/ViSeen/internal/codec"
	"github.com/erinwnash/ViSeen/internal/color"
)

// BuildOSCSequence constructs the complete, strictly formatted ANSI OSC + DECSCUSR
// byte sequence for applying a Palette. All color values are formatted directly from
// uint8 RGB channels, preventing any escape sequence injection.
func BuildOSCSequence(p color.Palette) []byte {
	var buf bytes.Buffer
	buf.Grow(320)

	// OSC 10: Foreground, OSC 11: Background, OSC 12: Cursor Color
	fmt.Fprintf(&buf, "\x1b]10;%s\x07", p.Foreground.Hex())
	fmt.Fprintf(&buf, "\x1b]11;%s\x07", p.Background.Hex())
	fmt.Fprintf(&buf, "\x1b]12;%s\x07", p.Cursor.Hex())

	// OSC 4: 16-color ANSI palette in a single combined sequence
	buf.WriteString("\x1b]4")
	for i := 0; i < 16; i++ {
		fmt.Fprintf(&buf, ";%d;%s", i, p.ANSI[i].Hex())
	}
	buf.WriteByte('\x07')

	// DECSCUSR: Cursor shape
	switch p.CursorStyle {
	case codec.CursorDefault:
		buf.WriteString("\x1b[0 q")
	case codec.CursorBlock:
		buf.WriteString("\x1b[2 q")
	case codec.CursorBar:
		buf.WriteString("\x1b[6 q")
	case codec.CursorUnderline:
		buf.WriteString("\x1b[4 q")
	}

	raw := buf.Bytes()
	if os.Getenv("TMUX") != "" {
		return wrapTmuxPassthrough(raw)
	}
	return raw
}

// BuildResetSequence returns OSC 104/110/111/112 + DECSCUSR 0 to restore terminal defaults.
func BuildResetSequence() []byte {
	seq := []byte("\x1b]104\x07\x1b]110\x07\x1b]111\x07\x1b]112\x07\x1b[0 q")
	if os.Getenv("TMUX") != "" {
		return wrapTmuxPassthrough(seq)
	}
	return seq
}

// wrapTmuxPassthrough wraps an ANSI sequence in a tmux DCS passthrough envelope,
// doubling every ESC byte inside the payload.
func wrapTmuxPassthrough(seq []byte) []byte {
	var out bytes.Buffer
	out.Grow(len(seq) + 32)
	out.WriteString("\x1bPtmux;")
	for _, b := range seq {
		if b == 0x1b {
			out.WriteByte(0x1b)
		}
		out.WriteByte(b)
	}
	out.WriteString("\x1b\\")
	return out.Bytes()
}

// ApplyPalette injects the palette into the active terminal using platform-native handlers.
func ApplyPalette(p color.Palette) error {
	return applyPlatform(p)
}

// ResetPalette restores the terminal's built-in default colors and cursor style.
func ResetPalette() error {
	return writeRawPlatform(BuildResetSequence())
}
