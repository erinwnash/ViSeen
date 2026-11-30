package color

import (
	"math"

	"github.com/erinwnash/ViSeen/internal/codec"
)

// RGBToOKLCH converts an 8-bit sRGB color into perceptually uniform OKLCH.
func RGBToOKLCH(c RGB) OKLCH {
	r := srgbToLinearChannel(float64(c.R) / 255.0)
	g := srgbToLinearChannel(float64(c.G) / 255.0)
	b := srgbToLinearChannel(float64(c.B) / 255.0)

	l := 0.4122214708*r + 0.5363325363*g + 0.0514459929*b
	m := 0.2119034982*r + 0.6806995451*g + 0.1073969566*b
	s := 0.0883024619*r + 0.2817188376*g + 0.6299787005*b

	l_ := math.Cbrt(l)
	m_ := math.Cbrt(m)
	s_ := math.Cbrt(s)

	L := 0.2104542553*l_ + 0.7936177850*m_ - 0.0040720468*s_
	a := 1.9779984951*l_ - 2.4285922050*m_ + 0.4505937099*s_
	bv := 0.0259040371*l_ + 0.7827717662*m_ - 0.8086757660*s_

	C := math.Hypot(a, bv)
	H := math.Atan2(bv, a) * 180.0 / math.Pi
	if H < 0 {
		H += 360.0
	}
	return OKLCH{L: clamp01(L), C: C, H: H}
}

// ClampRGB transforms an arbitrary 24-bit sRGB color through ViSeen's eye-safety rules:
//   - Softens harsh pure black/white extremes
//   - Clamps OKLCH chroma to the user's ChromaCap (and monochrome hue if active)
//   - Applies the user's Warmth blue-light filter
func ClampRGB(c RGB, s codec.State) RGB {
	ok := RGBToOKLCH(c)
	harmony := Harmonies[int(s.Palette)%len(Harmonies)]
	capVal := ChromaCapValue(s.ChromaCap)

	// Compress harsh extremes (avoid pure #000000 and #ffffff glare).
	ok.L = 0.14 + ok.L*(0.94-0.14)

	if harmony.Monochrome {
		ok.H = harmony.FgHue
		ok.C = math.Min(ok.C, math.Min(harmony.FgChroma, capVal))
	} else if ok.C > capVal {
		ok.C = capVal
	}

	return ToRGB(ok, s.Warmth)
}

// standardXterm256RGB returns the canonical xterm-256 sRGB color for index [16..255].
func standardXterm256RGB(idx int) RGB {
	if idx >= 16 && idx <= 231 {
		n := idx - 16
		rIdx := n / 36
		gIdx := (n % 36) / 6
		bIdx := n % 6
		levels := [6]uint8{0, 95, 135, 175, 215, 255}
		return RGB{R: levels[rIdx], G: levels[gIdx], B: levels[bIdx]}
	}
	if idx >= 232 && idx <= 255 {
		v := uint8(8 + (idx-232)*10)
		return RGB{R: v, G: v, B: v}
	}
	return RGB{}
}

// Generate256 produces the full 256-color eye-safe ANSI table:
//   - Indices 0..15 match p.ANSI[0..15]
//   - Indices 16..255 remap the xterm 6x6x6 cube and grayscale ramp through ClampRGB
func Generate256(s codec.State, p Palette) [256]RGB {
	var out [256]RGB
	for i := 0; i < 16; i++ {
		out[i] = p.ANSI[i]
	}
	for i := 16; i < 256; i++ {
		out[i] = ClampRGB(standardXterm256RGB(i), s)
	}
	return out
}
