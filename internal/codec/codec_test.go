package codec

import (
	"math/rand"
	"strings"
	"testing"
)

func TestWordlistIntegrity(t *testing.T) {
	seen := make(map[string]bool, WordCount)
	for i := 0; i < WordCount; i++ {
		w, err := WordAt(uint16(i))
		if err != nil {
			t.Fatalf("WordAt(%d) failed: %v", i, err)
		}
		if len(w) < 4 || len(w) > 7 {
			t.Fatalf("word %q length %d outside [4..7]", w, len(w))
		}
		for _, ch := range w {
			if ch < 'a' || ch > 'z' {
				t.Fatalf("word %q contains non-lowercase ASCII rune %q", w, ch)
			}
		}
		if seen[w] {
			t.Fatalf("duplicate word %q", w)
		}
		seen[w] = true
	}
}

func TestEncodeDecodeRoundTripRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	// Boundary states
	boundaries := []State{
		{0, 0, 0, 0, 0, 0, 0, 0},
		{MaxBgLuminance, MaxContrast, MaxWarmth, MaxChromaCap, MaxPalette, MaxBgHueOffset, MaxFgHueOffset, MaxCursorStyle},
		DefaultState(),
	}
	for _, st := range boundaries {
		phrase, err := Encode(st)
		if err != nil {
			t.Fatalf("Encode(%+v) error: %v", st, err)
		}
		got, err := Decode(phrase)
		if err != nil {
			t.Fatalf("Decode(%q) error: %v", phrase, err)
		}
		if got != st {
			t.Fatalf("round-trip mismatch: want %+v, got %+v (phrase=%q)", st, got, phrase)
		}
	}

	// 20,000 random valid states
	for i := 0; i < 20000; i++ {
		st := State{
			BgLuminance: uint8(rng.Intn(MaxBgLuminance + 1)),
			Contrast:    uint8(rng.Intn(MaxContrast + 1)),
			Warmth:      uint8(rng.Intn(MaxWarmth + 1)),
			ChromaCap:   uint8(rng.Intn(MaxChromaCap + 1)),
			Palette:     uint8(rng.Intn(MaxPalette + 1)),
			BgHueOffset: uint8(rng.Intn(MaxBgHueOffset + 1)),
			FgHueOffset: uint8(rng.Intn(MaxFgHueOffset + 1)),
			CursorStyle: CursorStyle(rng.Intn(MaxCursorStyle + 1)),
		}
		phrase, err := Encode(st)
		if err != nil {
			t.Fatalf("iter %d: Encode(%+v) error: %v", i, st, err)
		}
		got, err := Decode(phrase)
		if err != nil {
			t.Fatalf("iter %d: Decode(%q) error: %v", i, phrase, err)
		}
		if got != st {
			t.Fatalf("iter %d: round-trip mismatch: want %+v, got %+v", i, st, got)
		}
	}
}

func TestDecodeNormalization(t *testing.T) {
	st := DefaultState()
	phrase := MustEncode(st)
	parts := strings.Split(phrase, "-")

	variants := []string{
		strings.ToUpper(phrase),
		"  " + parts[0] + " " + parts[1] + " " + parts[2] + "  ",
		parts[0] + "_" + parts[1] + "_" + parts[2],
		"\t" + strings.ToUpper(parts[0]) + "  -  " + parts[1] + "\n" + parts[2],
	}
	for _, v := range variants {
		got, err := Decode(v)
		if err != nil {
			t.Fatalf("Decode(%q) failed: %v", v, err)
		}
		if got != st {
			t.Fatalf("Decode(%q) = %+v, want %+v", v, got, st)
		}
	}
}

func TestCRC8DetectsSingleWordTypos(t *testing.T) {
	rng := rand.New(rand.NewSource(99))
	const trials = 3000
	caught := 0

	for i := 0; i < trials; i++ {
		st := State{
			BgLuminance: uint8(rng.Intn(MaxBgLuminance + 1)),
			Contrast:    uint8(rng.Intn(MaxContrast + 1)),
			Warmth:      uint8(rng.Intn(MaxWarmth + 1)),
			ChromaCap:   uint8(rng.Intn(MaxChromaCap + 1)),
			Palette:     uint8(rng.Intn(MaxPalette + 1)),
			BgHueOffset: uint8(rng.Intn(MaxBgHueOffset + 1)),
			FgHueOffset: uint8(rng.Intn(MaxFgHueOffset + 1)),
			CursorStyle: CursorStyle(rng.Intn(MaxCursorStyle + 1)),
		}
		parts := strings.Split(MustEncode(st), "-")
		pos := i % 3
		origWord := parts[pos]
		// Pick a different valid dictionary word at position pos.
		newIdx := (uint16(rng.Intn(WordCount-1)) + wordIndex[origWord] + 1) % WordCount
		parts[pos] = words[newIdx]
		tampered := strings.Join(parts, "-")

		if _, err := Decode(tampered); err != nil {
			caught++
		}
	}

	// CRC-8 catches ~255/256 (99.61%) of arbitrary single-word substitutions.
	rate := float64(caught) / float64(trials)
	if rate < 0.99 {
		t.Fatalf("CRC-8 single-word typo detection rate too low: %.4f (%d/%d)", rate, caught, trials)
	}
}

func TestDecodeRejectsMaliciousOrInvalidInputs(t *testing.T) {
	cases := []string{
		"",
		"   ",
		"only-two",
		"one-two-three-four",
		"notaword-definitely-fake",
		"\x1b]11;#ff0000\x07-word-word",
		strings.Repeat("a", 200),
		"$(whoami)-`id`-;rm",
	}
	for _, tc := range cases {
		if _, err := Decode(tc); err == nil {
			t.Errorf("Decode(%q) unexpectedly succeeded", tc)
		}
	}
}
