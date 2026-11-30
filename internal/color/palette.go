package color

import (
	"math"

	"github.com/erinwnash/ViSeen/internal/codec"
)

// Palette is the resolved set of sRGB terminal colors and cursor style.
type Palette struct {
	Background     RGB
	Foreground     RGB
	Cursor         RGB
	ANSI           [16]RGB
	Extended       [240]RGB // Remapped xterm-256 colors (slots 16..255)
	CursorStyle    codec.CursorStyle
	TargetContrast float64
	ActualContrast float64
	ThemeName      string
	Kelvin         int
	IsLight        bool
}

// TargetContrastForLevel maps contrast [0..15] to WCAG contrast ratios 5.5:1 .. 14.0:1.
func TargetContrastForLevel(level uint8) float64 {
	if level > codec.MaxContrast {
		level = codec.MaxContrast
	}
	return 5.5 + (float64(level)/float64(codec.MaxContrast))*(14.0-5.5)
}

// BgLightnessForLevel maps BgLuminance [0..63] into two eye-safe bands that
// avoid the low-contrast middle-gray dead zone:
//   - 0..31:  Light mode paper/stone (OKLCH L = 0.950 down to 0.780)
//   - 32..63: Dark mode charcoal     (OKLCH L = 0.340 down to 0.180)
func BgLightnessForLevel(level uint8) (l float64, isLight bool) {
	if level <= 31 {
		t := float64(level) / 31.0
		return 0.950 - t*(0.950-0.780), true
	}
	t := float64(level-32) / 31.0
	return 0.340 - t*(0.340-0.180), false
}

// ChromaCapValue maps ChromaCap [0..15] to maximum OKLCH chroma [0.00 .. 0.16].
func ChromaCapValue(level uint8) float64 {
	if level > codec.MaxChromaCap {
		level = codec.MaxChromaCap
	}
	return (float64(level) / float64(codec.MaxChromaCap)) * 0.16
}

// Generate computes the complete perceptual Palette for a given codec.State.
func Generate(s codec.State) Palette {
	harmony := Harmonies[int(s.Palette)%len(Harmonies)]
	bgL, isLight := BgLightnessForLevel(s.BgLuminance)
	chromaCap := ChromaCapValue(s.ChromaCap)
	targetContrast := TargetContrastForLevel(s.Contrast)

	// Scale background chroma gently with chroma cap so monochrome cap=0 yields neutral gray.
	bgC := math.Min(harmony.BgChroma, chromaCap*0.25)
	if harmony.Monochrome && s.ChromaCap > 0 {
		bgC = math.Min(harmony.BgChroma, chromaCap*0.35)
	}
	bgRGB := ToRGB(OKLCH{L: bgL, C: bgC, H: harmony.BgHue}, s.Warmth)

	// Foreground: solve lightness for target contrast ratio.
	fgC := math.Min(harmony.FgChroma, chromaCap*0.50)
	if harmony.Monochrome {
		fgC = math.Min(harmony.FgChroma, chromaCap)
	}
	fgRGB := solveForContrast(bgRGB, isLight, targetContrast, fgC, harmony.FgHue, s.Warmth)
	actualContrast := ContrastRatio(bgRGB, fgRGB)

	// Cursor: high-visibility accent (>= 5.5:1 contrast against background).
	cursorC := math.Min(0.11, chromaCap)
	if harmony.Monochrome {
		cursorC = math.Min(harmony.FgChroma*1.15, chromaCap)
	}
	cursorContrast := math.Max(5.5, math.Min(targetContrast, 9.0))
	cursorRGB := solveForContrast(bgRGB, isLight, cursorContrast, cursorC, harmony.CursorHue, s.Warmth)

	// Build 16-color ANSI palette.
	var ansi [16]RGB

	// Slot 0 (Black) & 8 (Bright Black / Comments)
	// Slot 7 (White) & 15 (Bright White)
	if isLight {
		// On light themes, ANSI 0 is dark ink, ANSI 8 is muted comment, ANSI 7 is soft surface, ANSI 15 is bright paper.
		ansi[0] = solveForContrast(bgRGB, true, math.Max(7.0, targetContrast), fgC*0.5, harmony.FgHue, s.Warmth)
		ansi[8] = solveForContrast(bgRGB, true, 3.6, fgC*0.5, harmony.FgHue, s.Warmth)
		ansi[7] = ToRGB(OKLCH{L: math.Max(0.70, bgL-0.06), C: bgC, H: harmony.BgHue}, s.Warmth)
		ansi[15] = ToRGB(OKLCH{L: math.Min(0.98, bgL+0.03), C: bgC * 0.5, H: harmony.BgHue}, s.Warmth)
	} else {
		// On dark themes, ANSI 0 is deep surface, ANSI 8 is muted comment, ANSI 7 is main text, ANSI 15 is crisp highlight.
		ansi[0] = ToRGB(OKLCH{L: math.Max(0.12, bgL-0.05), C: bgC, H: harmony.BgHue}, s.Warmth)
		ansi[8] = solveForContrast(bgRGB, false, 3.4, fgC*0.5, harmony.FgHue, s.Warmth)
		ansi[7] = fgRGB
		ansi[15] = solveForContrast(bgRGB, false, math.Min(15.0, targetContrast+1.5), fgC*0.6, harmony.FgHue, s.Warmth)
	}

	// Accents 1..6 (Red, Green, Yellow, Blue, Magenta, Cyan) and Bright Accents 9..14.
	normalContrast := math.Max(4.6, math.Min(targetContrast*0.72, 7.5))
	brightContrast := math.Max(5.5, math.Min(targetContrast*0.88, 9.5))

	for i := 0; i < 6; i++ {
		hue := harmony.AccentHues[i]
		cNorm := math.Min(0.115, chromaCap)
		cBright := math.Min(0.145, chromaCap)
		if harmony.Monochrome {
			// Distinguish accents by lightness/subtle chroma steps in monochrome modes.
			cNorm = math.Min(harmony.FgChroma*(0.65+0.08*float64(i)), chromaCap)
			cBright = math.Min(harmony.FgChroma*(0.85+0.06*float64(i)), chromaCap)
		}
		ansi[1+i] = solveForContrast(bgRGB, isLight, normalContrast, cNorm, hue, s.Warmth)
		ansi[9+i] = solveForContrast(bgRGB, isLight, brightContrast, cBright, hue, s.Warmth)
	}

	var extended [240]RGB
	for i := 0; i < 240; i++ {
		extended[i] = ClampRGB(standardXterm256RGB(16+i), s)
	}

	return Palette{
		Background:     bgRGB,
		Foreground:     fgRGB,
		Cursor:         cursorRGB,
		ANSI:           ansi,
		Extended:       extended,
		CursorStyle:    s.CursorStyle,
		TargetContrast: targetContrast,
		ActualContrast: actualContrast,
		ThemeName:      harmony.Name,
		Kelvin:         KelvinForWarmth(s.Warmth),
		IsLight:        isLight,
	}
}

// solveForContrast binary-searches OKLCH lightness L to achieve targetContrast
// against bgRGB, searching darker for light backgrounds and lighter for dark backgrounds.
func solveForContrast(bgRGB RGB, isLightBg bool, targetContrast, chroma, hue float64, warmth uint8) RGB {
	// If light background, darker L increases contrast (L in [0.02, 0.85]).
	// If dark background, lighter L increases contrast (L in [0.20, 0.99]).
	if isLightBg {
		lo, hi := 0.02, 0.85
		best := ToRGB(OKLCH{L: lo, C: chroma, H: hue}, warmth)
		// If even the darkest possible color can't meet target, reduce chroma to maximize contrast.
		if ContrastRatio(bgRGB, best) < targetContrast {
			neutralDark := ToRGB(OKLCH{L: 0.01, C: 0, H: hue}, warmth)
			if ContrastRatio(bgRGB, neutralDark) > ContrastRatio(bgRGB, best) {
				return neutralDark
			}
			return best
		}
		for i := 0; i < 24; i++ {
			mid := 0.5 * (lo + hi)
			cand := ToRGB(OKLCH{L: mid, C: chroma, H: hue}, warmth)
			if ContrastRatio(bgRGB, cand) >= targetContrast {
				lo = mid // can go lighter and still meet contrast
				best = cand
			} else {
				hi = mid // too light, need darker
			}
		}
		return best
	}

	lo, hi := 0.20, 0.995
	best := ToRGB(OKLCH{L: hi, C: chroma, H: hue}, warmth)
	if ContrastRatio(bgRGB, best) < targetContrast {
		neutralLight := ToRGB(OKLCH{L: 0.995, C: 0, H: hue}, warmth)
		if ContrastRatio(bgRGB, neutralLight) > ContrastRatio(bgRGB, best) {
			return neutralLight
		}
		return best
	}
	for i := 0; i < 24; i++ {
		mid := 0.5 * (lo + hi)
		cand := ToRGB(OKLCH{L: mid, C: chroma, H: hue}, warmth)
		if ContrastRatio(bgRGB, cand) >= targetContrast {
			hi = mid // can go darker and still meet contrast
			best = cand
		} else {
			lo = mid // too dark, need lighter
		}
	}
	return best
}
