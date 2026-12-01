package color

import (
	"testing"

	"github.com/erinwnash/ViSeen/internal/codec"
)

func TestWCAGContrastAcrossAllLuminanceAndWarmth(t *testing.T) {
	// Verify every combination of BgLuminance (0..31) x Warmth (0..15)
	// guarantees >= 5.5:1 foreground contrast, automatic polarity flip,
	// cursor matching text color, and readable accents (>= 4.4:1).
	for lum := uint8(0); lum <= codec.MaxBgLuminance; lum++ {
		for warmth := uint8(0); warmth <= codec.MaxWarmth; warmth++ {
			st := codec.State{
				BgLuminance: lum,
				Contrast:    3, // target ~9.1:1
				Warmth:      warmth,
				ChromaCap:   5,
				Palette:     (lum + warmth) % 16,
				BgHueOffset: (lum * 3) % 32,
				FgHueOffset: (warmth * 2) % 32,
				CursorStyle: codec.CursorBlock,
			}
			p := Generate(st)

			if p.ActualContrast < 5.5 {
				t.Fatalf("lum=%d warmth=%d theme=%s: foreground contrast %.2f < 5.5",
					lum, warmth, p.ThemeName, p.ActualContrast)
			}

			// Cursor must match foreground text color.
			if p.Cursor != p.Foreground {
				t.Fatalf("lum=%d warmth=%d: cursor %s != foreground %s", lum, warmth, p.Cursor.Hex(), p.Foreground.Hex())
			}

			// Automatic polarity check.
			bgY := RelativeLuminance(p.Background)
			fgY := RelativeLuminance(p.Foreground)
			if p.IsLight && fgY >= bgY {
				t.Fatalf("lum=%d warmth=%d: light mode should have darker foreground (bgY=%.3f fgY=%.3f)", lum, warmth, bgY, fgY)
			}
			if !p.IsLight && fgY <= bgY {
				t.Fatalf("lum=%d warmth=%d: dark mode should have lighter foreground (bgY=%.3f fgY=%.3f)", lum, warmth, bgY, fgY)
			}

			// No harsh pure black or pure white backgrounds.
			if p.Background == (RGB{0, 0, 0}) || p.Background == (RGB{255, 255, 255}) {
				t.Fatalf("lum=%d warmth=%d: background hit harsh extreme %s", lum, warmth, p.Background.Hex())
			}

			// All 12 ANSI accent colors (1..6 and 9..14) must stay legible.
			for _, idx := range []int{1, 2, 3, 4, 5, 6, 9, 10, 11, 12, 13, 14} {
				cr := ContrastRatio(p.Background, p.ANSI[idx])
				if cr < 4.4 {
					t.Fatalf("lum=%d warmth=%d theme=%s ansi[%d]: contrast %.2f < 4.4",
						lum, warmth, p.ThemeName, idx, cr)
				}
			}
		}
	}
}

func TestChromaCapZeroIsNeutralGrayscaleAt6500K(t *testing.T) {
	st := codec.State{
		BgLuminance: 20,
		Contrast:    4,
		Warmth:      0, // 6500K neutral
		ChromaCap:   0, // zero chroma
		Palette:     3,
		CursorStyle: codec.CursorBar,
	}
	p := Generate(st)
	checkGray := func(name string, c RGB) {
		t.Helper()
		diffRG := int(c.R) - int(c.G)
		diffGB := int(c.G) - int(c.B)
		if diffRG < -1 || diffRG > 1 || diffGB < -1 || diffGB > 1 {
			t.Errorf("%s expected neutral grayscale at ChromaCap=0/6500K, got %s", name, c.Hex())
		}
	}
	checkGray("Background", p.Background)
	checkGray("Foreground", p.Foreground)
	checkGray("Cursor", p.Cursor)
	for i := 0; i < 16; i++ {
		checkGray("ANSI", p.ANSI[i])
	}
}

func TestWarmthAttenuatesBlueLightMonotonically(t *testing.T) {
	prevRatio := 2.0
	for w := uint8(0); w <= codec.MaxWarmth; w++ {
		c := ToRGB(OKLCH{L: 0.85, C: 0.0, H: 0}, w)
		ratio := float64(c.B) / float64(c.R)
		if ratio > prevRatio+0.01 {
			t.Fatalf("warmth %d: B/R ratio increased from %.4f to %.4f", w, prevRatio, ratio)
		}
		prevRatio = ratio
	}
	if prevRatio >= 0.85 {
		t.Fatalf("expected noticeable blue-light attenuation at 2700K, got B/R=%.3f", prevRatio)
	}
}

func TestClampRGBAndGenerate256(t *testing.T) {
	st := codec.State{
		BgLuminance: 20,
		Contrast:    4,
		Warmth:      12,
		ChromaCap:   2, // Low chroma cap
		Palette:     0,
		CursorStyle: codec.CursorBlock,
	}
	// Harsh neon magenta (#ff00ff) should be softened & chroma-clamped.
	clamped := ClampRGB(RGB{255, 0, 255}, st)
	ok := RGBToOKLCH(clamped)
	if ok.C > ChromaCapValue(st.ChromaCap)+0.03 {
		t.Fatalf("ClampRGB did not clamp chroma: got %.3f, cap %.3f", ok.C, ChromaCapValue(st.ChromaCap))
	}
	// Pure black & pure white should be softened away from harsh extremes.
	if c := ClampRGB(RGB{0, 0, 0}, st); c == (RGB{0, 0, 0}) {
		t.Fatalf("expected pure black to be softened, got %s", c.Hex())
	}
	if c := ClampRGB(RGB{255, 255, 255}, st); c == (RGB{255, 255, 255}) {
		t.Fatalf("expected pure white to be softened, got %s", c.Hex())
	}

	p := Generate(st)
	full := Generate256(st, p)
	for i := 0; i < 16; i++ {
		if full[i] != p.ANSI[i] {
			t.Fatalf("Generate256[%d] mismatch", i)
		}
	}
	for i := 16; i < 256; i++ {
		if full[i] != p.Extended[i-16] {
			t.Fatalf("Generate256[%d] != Palette.Extended[%d]", i, i-16)
		}
	}
}
