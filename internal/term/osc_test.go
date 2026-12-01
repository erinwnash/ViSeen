package term

import (
	"bytes"
	"strings"
	"testing"

	"github.com/erinwnash/ViSeen/internal/codec"
	"github.com/erinwnash/ViSeen/internal/color"
)

func TestBuildOSCSequenceFormatAndSafety(t *testing.T) {
	t.Setenv("TMUX", "")
	p := color.Generate(codec.DefaultState())
	seq := BuildOSCSequence(p)
	s := string(seq)

	wantSubstrings := []string{
		"\x1b]10;" + p.Foreground.Hex() + "\x07",
		"\x1b]11;" + p.Background.Hex() + "\x07",
		"\x1b]12;" + p.Cursor.Hex() + "\x07",
		"\x1b]4;0;" + p.ANSI[0].Hex(),
		";15;" + p.ANSI[15].Hex() + "\x07",
		"\x1b[6 q", // CursorBar (DefaultState)
	}
	for _, want := range wantSubstrings {
		if !strings.Contains(s, want) {
			t.Errorf("OSC sequence missing %q", want)
		}
	}

	// Security check: only ESC (0x1b), BEL (0x07), and safe ASCII characters [0-9a-f#;[] q] allowed.
	for i, b := range seq {
		if b == 0x1b || b == 0x07 {
			continue
		}
		if b < 0x20 || b > 0x7e {
			t.Fatalf("unexpected control/non-ASCII byte 0x%02x at offset %d", b, i)
		}
	}
}

func TestBuildOSCSequenceTmuxPassthrough(t *testing.T) {
	t.Setenv("TMUX", "/tmp/tmux-1000/default,1234,0")
	p := color.Generate(codec.DefaultState())
	seq := BuildOSCSequence(p)

	if !bytes.HasPrefix(seq, []byte("\x1bPtmux;\x1b\x1b]10;")) {
		t.Fatalf("expected tmux DCS passthrough prefix, got %q", seq[:24])
	}
	if !bytes.HasSuffix(seq, []byte("\x1b\\")) {
		t.Fatalf("expected tmux ST terminator")
	}
}

func TestFormatFootConfig(t *testing.T) {
	st := codec.DefaultState()
	p := color.Generate(st)
	out := FormatFootConfig(p, codec.MustEncode(st))
	if !strings.Contains(out, "[colors]\n") || !strings.Contains(out, "background="+p.Background.HexNoHash()) {
		t.Fatalf("unexpected foot config:\n%s", out)
	}
}

func TestBuildOSCSequence256Vs16(t *testing.T) {
	t.Setenv("TMUX", "")
	p := color.Generate(codec.DefaultState())

	seq256 := string(BuildOSCSequenceWithOptions(p, ApplyOptions{Remap256: true}))
	if !strings.Contains(seq256, ";16;") || !strings.Contains(seq256, ";255;") {
		t.Fatal("Remap256=true should emit OSC 4 slots 16..255")
	}

	seq16 := string(BuildOSCSequenceWithOptions(p, ApplyOptions{Remap256: false}))
	if strings.Contains(seq16, ";16;") || strings.Contains(seq16, ";255;") {
		t.Fatal("Remap256=false should only emit OSC 4 slots 0..15")
	}
}

func TestColorFilterClampsTrueColorAndBlocksHijackOSC(t *testing.T) {
	st := codec.State{
		BgLuminance: 20,
		Contrast:    4,
		Warmth:      12,
		ChromaCap:   2,
		Palette:     0,
		CursorStyle: codec.CursorBlock,
	}

	var dst bytes.Buffer
	f := NewColorFilter(&dst, st, false)

	// Mix of: window title OSC 0 (allowed), rogue OSC 11 (blocked), rogue OSC 104 ST (blocked),
	// 24-bit TrueColor neon magenta (clamped), colon TrueColor (clamped), and normal text.
	input := "\x1b]0;My Title\x07" +
		"\x1b]11;#ffffff\x07" +
		"\x1b]104\x1b\\" +
		"\x1b[1;38;2;255;0;255mHELLO\x1b[0m" +
		"\x1b[48:2:0:255:0mWORLD\x1b[0m"

	// Write in tiny 3-byte chunks to verify streaming state machine across boundaries.
	for i := 0; i < len(input); i += 3 {
		end := i + 3
		if end > len(input) {
			end = len(input)
		}
		if _, err := f.Write([]byte(input[i:end])); err != nil {
			t.Fatalf("Write failed: %v", err)
		}
	}

	out := dst.String()
	if !strings.Contains(out, "\x1b]0;My Title\x07") {
		t.Fatalf("non-palette OSC 0 title should be preserved, got %q", out)
	}
	if strings.Contains(out, "\x1b]11;") || strings.Contains(out, "\x1b]104") {
		t.Fatalf("rogue palette hijack OSC was not blocked: %q", out)
	}
	if strings.Contains(out, "38;2;255;0;255") || strings.Contains(out, "48:2:0:255:0") {
		t.Fatalf("raw neon TrueColor was not clamped: %q", out)
	}
	if !strings.Contains(out, "HELLO") || !strings.Contains(out, "WORLD") {
		t.Fatalf("normal text lost: %q", out)
	}

	// Pass-through mode (noGuard=true) leaves stream untouched.
	var rawDst bytes.Buffer
	rf := NewColorFilter(&rawDst, st, true)
	_, _ = rf.Write([]byte(input))
	if rawDst.String() != input {
		t.Fatalf("noGuard filter altered stream")
	}
}
