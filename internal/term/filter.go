package term

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/erinwnash/ViSeen/internal/codec"
	"github.com/erinwnash/ViSeen/internal/color"
)

type filterState int

const (
	fsNormal filterState = iota
	fsEsc
	fsCSI
	fsOSC
	fsOSCEsc
)

// ColorFilter is a streaming ANSI escape sequence filter that intercepts:
//   - 24-bit TrueColor SGR sequences (38;2;R;G;B / 48;2;R;G;B and colon forms),
//     clamping their RGB values through ViSeen's OKLCH warmth and chroma rules.
//   - Rogue OSC palette-hijack sequences (OSC 4, 10, 11, 12, 104, 110, 111, 112),
//     dropping them so child TUIs cannot overwrite or reset your eye-safe palette.
//
// When noGuard is true, all bytes pass through untouched.
type ColorFilter struct {
	dst     io.Writer
	state   codec.State
	noGuard bool

	fs  filterState
	buf bytes.Buffer
}

// NewColorFilter wraps dst with a real-time eye-safe ANSI stream filter.
func NewColorFilter(dst io.Writer, state codec.State, noGuard bool) *ColorFilter {
	return &ColorFilter{
		dst:     dst,
		state:   state,
		noGuard: noGuard,
	}
}

// Write processes p byte-by-byte through the ANSI state machine and flushes to dst.
func (f *ColorFilter) Write(p []byte) (int, error) {
	if f.noGuard {
		return f.dst.Write(p)
	}

	var out bytes.Buffer
	out.Grow(len(p))

	for _, b := range p {
		switch f.fs {
		case fsNormal:
			if b == 0x1b {
				f.fs = fsEsc
			} else {
				out.WriteByte(b)
			}

		case fsEsc:
			switch b {
			case '[':
				f.fs = fsCSI
				f.buf.Reset()
			case ']':
				f.fs = fsOSC
				f.buf.Reset()
			default:
				// Other 2-byte ESC sequence: pass through untouched.
				out.WriteByte(0x1b)
				out.WriteByte(b)
				f.fs = fsNormal
			}

		case fsCSI:
			// Final byte of CSI sequence is in 0x40..0x7E.
			if b >= 0x40 && b <= 0x7e {
				if b == 'm' {
					out.WriteString("\x1b[")
					out.WriteString(f.rewriteSGR(f.buf.String()))
					out.WriteByte('m')
				} else {
					out.WriteString("\x1b[")
					out.Write(f.buf.Bytes())
					out.WriteByte(b)
				}
				f.buf.Reset()
				f.fs = fsNormal
			} else {
				f.buf.WriteByte(b)
				// Safety bound: prevent unbounded buffering on malformed streams.
				if f.buf.Len() > 256 {
					out.WriteString("\x1b[")
					out.Write(f.buf.Bytes())
					f.buf.Reset()
					f.fs = fsNormal
				}
			}

		case fsOSC:
			if b == 0x07 { // BEL terminator
				if !isPaletteHijackOSC(f.buf.String()) {
					out.WriteString("\x1b]")
					out.Write(f.buf.Bytes())
					out.WriteByte(0x07)
				}
				f.buf.Reset()
				f.fs = fsNormal
			} else if b == 0x1b {
				f.fs = fsOSCEsc
			} else {
				f.buf.WriteByte(b)
				if f.buf.Len() > 4096 {
					out.WriteString("\x1b]")
					out.Write(f.buf.Bytes())
					f.buf.Reset()
					f.fs = fsNormal
				}
			}

		case fsOSCEsc:
			if b == '\\' { // ST terminator (\x1b\\)
				if !isPaletteHijackOSC(f.buf.String()) {
					out.WriteString("\x1b]")
					out.Write(f.buf.Bytes())
					out.WriteString("\x1b\\")
				}
				f.buf.Reset()
				f.fs = fsNormal
			} else {
				// Not ST; preserve bytes and continue.
				f.buf.WriteByte(0x1b)
				f.buf.WriteByte(b)
				f.fs = fsOSC
			}
		}
	}

	if out.Len() > 0 {
		if _, err := f.dst.Write(out.Bytes()); err != nil {
			return 0, err
		}
	}
	return len(p), nil
}

// isPaletteHijackOSC returns true for OSC codes that modify or reset terminal palette colors.
func isPaletteHijackOSC(body string) bool {
	code := body
	if idx := strings.IndexByte(body, ';'); idx >= 0 {
		code = body[:idx]
	}
	switch code {
	case "4", "10", "11", "12", "104", "110", "111", "112":
		return true
	default:
		return false
	}
}

// rewriteSGR clamps 24-bit TrueColor parameters (38;2;R;G;B, 48;2;R;G;B, and colon forms)
// through ViSeen's OKLCH warmth and chroma rules while preserving all other SGR attributes.
func (f *ColorFilter) rewriteSGR(params string) string {
	if !strings.Contains(params, "38") && !strings.Contains(params, "48") {
		return params
	}
	tokens := strings.Split(params, ";")
	out := make([]string, 0, len(tokens))

	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		// Colon-separated TrueColor form: 38:2:R:G:B or 38:2::R:G:B (and 48:...)
		if strings.HasPrefix(tok, "38:2:") || strings.HasPrefix(tok, "48:2:") {
			out = append(out, f.rewriteColonTrueColor(tok))
			continue
		}
		// Semicolon-separated TrueColor form: 38;2;R;G;B or 48;2;R;G;B
		if (tok == "38" || tok == "48") && i+4 < len(tokens) && tokens[i+1] == "2" {
			r, okR := parseByte(tokens[i+2])
			g, okG := parseByte(tokens[i+3])
			b, okB := parseByte(tokens[i+4])
			if okR && okG && okB {
				clamped := color.ClampRGB(color.RGB{R: r, G: g, B: b}, f.state)
				out = append(out, tok, "2",
					strconv.Itoa(int(clamped.R)),
					strconv.Itoa(int(clamped.G)),
					strconv.Itoa(int(clamped.B)),
				)
				i += 4
				continue
			}
		}
		out = append(out, tok)
	}
	return strings.Join(out, ";")
}

func (f *ColorFilter) rewriteColonTrueColor(tok string) string {
	parts := strings.Split(tok, ":")
	// Forms: 38:2:R:G:B (len 5) or 38:2:cs:R:G:B (len 6)
	if len(parts) == 5 {
		r, okR := parseByte(parts[2])
		g, okG := parseByte(parts[3])
		b, okB := parseByte(parts[4])
		if okR && okG && okB {
			c := color.ClampRGB(color.RGB{R: r, G: g, B: b}, f.state)
			return fmt.Sprintf("%s:2:%d:%d:%d", parts[0], c.R, c.G, c.B)
		}
	} else if len(parts) >= 6 {
		r, okR := parseByte(parts[3])
		g, okG := parseByte(parts[4])
		b, okB := parseByte(parts[5])
		if okR && okG && okB {
			c := color.ClampRGB(color.RGB{R: r, G: g, B: b}, f.state)
			parts[3] = strconv.Itoa(int(c.R))
			parts[4] = strconv.Itoa(int(c.G))
			parts[5] = strconv.Itoa(int(c.B))
			return strings.Join(parts, ":")
		}
	}
	return tok
}

func parseByte(s string) (uint8, bool) {
	v, err := strconv.Atoi(s)
	if err != nil || v < 0 || v > 255 {
		return 0, false
	}
	return uint8(v), true
}
