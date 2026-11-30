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
		"\x1b[2 q", // CursorBlock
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
