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
	BgHueDegrees   float64
	FgHueDegrees   float64
	Kelvin         int
	IsLight        bool
}

// TargetContrastForLevel maps contrast [0..7] to WCAG contrast ratios 5.5:1 .. 14.0:1.
func TargetContrastForLevel(level uint8) float64 {
	if level > codec.MaxContrast {
		level = codec.MaxContrast
	}
	return 5.5 + (float64(level)/float64(codec.MaxContrast))*(14.0-5.5)
}

// BgLightnessForLevel maps BgLuminance [0..31] into two eye-safe bands that avoid
// harsh #FFFFFF glare, middle-gray low contrast, and near-black halation:
//   - 0..15:  Light mode matte paper/stone (OKLCH L = 0.935 down to 0.790)
//   - 16..31: Dark mode elevated charcoal  (OKLCH L = 0.355 down to 0.245)
func BgLightnessForLevel(level uint8) (l float64, isLight bool) {
	if level <= 15 {
		t := float64(level) / 15.0
		return 0.935 - t*(0.935-0.790), true
	}
	t := float64(level-16) / 15.0
	return 0.355 - t*(0.355-0.245), false
}

// ChromaCapValue maps ChromaCap [0..7] to maximum OKLCH chroma [0.00 .. 0.16].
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

	// Apply 360-degree OKLCH hue rotations (32 steps x 11.25 deg).
	bgHue := math.Mod(harmony.BgHue+float64(s.BgHueOffset)*11.25, 360.0)
	fgHue := math.Mod(harmony.FgHue+float64(s.FgHueOffset)*11.25, 360.0)

	// Background chroma: gentle tint (boosted slightly when user explicitly rotates BG hue).
	baseBgC := harmony.BgChroma
	if s.BgHueOffset != 0 && baseBgC < 0.022 {
		baseBgC = 0.022
	}
	bgC := math.Min(baseBgC, chromaCap*0.35)
	bgRGB := ToRGB(OKLCH{L: bgL, C: bgC, H: bgHue}, s.Warmth)

	// Foreground chroma: solve lightness for target contrast ratio.
	baseFgC := harmony.FgChroma
	if s.FgHueOffset != 0 && baseFgC < 0.045 {
		baseFgC = 0.045
	}
	fgC := math.Min(baseFgC, chromaCap*0.65)
	if harmony.Monochrome && s.FgHueOffset == 0 {
		fgC = math.Min(harmony.FgChroma, chromaCap)
	}
	fgRGB := solveForContrast(bgRGB, isLight, targetContrast, fgC, fgHue, s.Warmth)
	actualContrast := ContrastRatio(bgRGB, fgRGB)

	// Cursor matches foreground text color to eliminate competing focal hues while
	// preserving exact WCAG contrast against the background.
	cursorRGB := fgRGB

	// Build 16-color ANSI palette.
	var ansi [16]RGB
	if isLight {
		ansi[0] = solveForContrast(bgRGB, true, math.Max(7.0, targetContrast), fgC*0.5, fgHue, s.Warmth)
		ansi[8] = solveForContrast(bgRGB, true, 3.6, fgC*0.5, fgHue, s.Warmth)
		ansi[7] = ToRGB(OKLCH{L: math.Max(0.70, bgL-0.06), C: bgC, H: bgHue}, s.Warmth)
		ansi[15] = ToRGB(OKLCH{L: math.Min(0.97, bgL+0.03), C: bgC * 0.5, H: bgHue}, s.Warmth)
	} else {
		ansi[0] = ToRGB(OKLCH{L: math.Max(0.18, bgL-0.04), C: bgC, H: bgHue}, s.Warmth)
		ansi[8] = solveForContrast(bgRGB, false, 3.4, fgC*0.5, fgHue, s.Warmth)
		ansi[7] = fgRGB
		ansi[15] = solveForContrast(bgRGB, false, math.Min(14.5, targetContrast+1.2), fgC*0.6, fgHue, s.Warmth)
	}

	// Accents 1..6 (Red, Green, Yellow, Blue, Magenta, Cyan) and Bright Accents 9..14.
	normalContrast := math.Max(4.6, math.Min(targetContrast*0.72, 7.5))
	brightContrast := math.Max(5.5, math.Min(targetContrast*0.88, 9.5))

	for i := 0; i < 6; i++ {
		hue := harmony.AccentHues[i]
		cNorm := math.Min(0.115, chromaCap)
		cBright := math.Min(0.145, chromaCap)
		if harmony.Monochrome {
			hue = fgHue
			cNorm = math.Min(math.Max(harmony.FgChroma, 0.04)*(0.65+0.08*float64(i)), chromaCap)
			cBright = math.Min(math.Max(harmony.FgChroma, 0.04)*(0.85+0.06*float64(i)), chromaCap)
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
		BgHueDegrees:   bgHue,
		FgHueDegrees:   fgHue,
		Kelvin:         KelvinForWarmth(s.Warmth),
		IsLight:        isLight,
	}
}

// solveForContrast binary-searches OKLCH lightness L to achieve targetContrast
// against bgRGB, searching darker for light backgrounds and lighter for dark backgrounds.
func solveForContrast(bgRGB RGB, isLightBg bool, targetContrast, chroma, hue float64, warmth uint8) RGB {
	if isLightBg {
		lo, hi := 0.02, 0.85
		best := ToRGB(OKLCH{L: lo, C: chroma, H: hue}, warmth)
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
				lo = mid
				best = cand
			} else {
				hi = mid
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
			hi = mid
			best = cand
		} else {
			lo = mid
		}
	}
	return best
}
