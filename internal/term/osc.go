package term

import (
	"bytes"
	"fmt"
	"os"

	"github.com/erinwnash/ViSeen/internal/codec"
	"github.com/erinwnash/ViSeen/internal/color"
)

// ApplyOptions controls optional universal enforcement behaviors.
type ApplyOptions struct {
	// Remap256 remaps extended ANSI palette slots 16..255 via chunked OSC 4 sequences
	// so 256-color TUIs automatically inherit ViSeen's warmth and chroma cap.
	Remap256 bool
}

// DefaultApplyOptions returns the default universal protection options (all enabled).
func DefaultApplyOptions() ApplyOptions {
	return ApplyOptions{Remap256: true}
}

// BuildOSCSequence constructs the complete ANSI OSC + DECSCUSR sequence with default options.
func BuildOSCSequence(p color.Palette) []byte {
	return BuildOSCSequenceWithOptions(p, DefaultApplyOptions())
}

// BuildOSCSequenceWithOptions constructs the strictly formatted ANSI OSC + DECSCUSR
// byte sequence for applying a Palette. All color values are formatted directly from
// uint8 RGB channels, preventing any escape sequence injection.
func BuildOSCSequenceWithOptions(p color.Palette, opts ApplyOptions) []byte {
	var buf bytes.Buffer
	if opts.Remap256 {
		buf.Grow(3200)
	} else {
		buf.Grow(320)
	}

	// OSC 10: Foreground, OSC 11: Background, OSC 12: Cursor Color
	fmt.Fprintf(&buf, "\x1b]10;%s\x07", p.Foreground.Hex())
	fmt.Fprintf(&buf, "\x1b]11;%s\x07", p.Background.Hex())
	fmt.Fprintf(&buf, "\x1b]12;%s\x07", p.Cursor.Hex())

	// OSC 4: 16-color ANSI palette
	buf.WriteString("\x1b]4")
	for i := 0; i < 16; i++ {
		fmt.Fprintf(&buf, ";%d;%s", i, p.ANSI[i].Hex())
	}
	buf.WriteByte('\x07')

	// OSC 4 (16..255): Chunked in batches of 64 entries (~700 bytes each)
	// so no terminal OSC buffer limit is ever exceeded.
	if opts.Remap256 {
		const chunkSize = 64
		for start := 0; start < 240; start += chunkSize {
			end := start + chunkSize
			if end > 240 {
				end = 240
			}
			buf.WriteString("\x1b]4")
			for i := start; i < end; i++ {
				fmt.Fprintf(&buf, ";%d;%s", 16+i, p.Extended[i].Hex())
			}
			buf.WriteByte('\x07')
		}
	}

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

	// Reset any active SGR text/background attribute so subsequent text immediately
	// renders with the newly applied OSC 10 foreground and OSC 11 background.
	buf.WriteString("\x1b[0m")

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

// ApplyPalette injects the palette into the active terminal with default options.
func ApplyPalette(p color.Palette) error {
	return ApplyPaletteWithOptions(p, DefaultApplyOptions())
}

// ApplyPaletteWithOptions injects the palette with explicit enforcement options.
func ApplyPaletteWithOptions(p color.Palette, opts ApplyOptions) error {
	return applyPlatform(p, opts)
}

// ResetPalette restores the terminal's built-in default colors and cursor style.
func ResetPalette() error {
	return writeRawPlatform(BuildResetSequence())
}
