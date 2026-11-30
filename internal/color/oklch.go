package color

import (
	"fmt"
	"math"
)

// RGB represents an 8-bit sRGB color.
type RGB struct {
	R, G, B uint8
}

// Hex formats the color strictly as "#rrggbb" (safe for terminal OSC injection).
func (c RGB) Hex() string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// HexNoHash formats the color strictly as "rrggbb".
func (c RGB) HexNoHash() string {
	return fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B)
}

// RGB16 returns 16-bit per-channel values (0..65535) for AppleScript / X11.
func (c RGB) RGB16() (uint16, uint16, uint16) {
	return uint16(c.R) * 257, uint16(c.G) * 257, uint16(c.B) * 257
}

// COLORREF returns a Win32 COLORREF (0x00BBGGRR) for legacy conhost.exe.
func (c RGB) COLORREF() uint32 {
	return uint32(c.R) | (uint32(c.G) << 8) | (uint32(c.B) << 16)
}

// OKLCH represents a perceptually uniform color in OKLCH space.
// L is in [0, 1], C >= 0, H is in degrees [0, 360).
type OKLCH struct {
	L, C, H float64
}

// linearRGB holds unclipped linear sRGB components.
type linearRGB struct {
	R, G, B float64
}

// oklchToLinearSRGB converts OKLCH -> OKLab -> LMS -> Linear sRGB.
func oklchToLinearSRGB(c OKLCH) linearRGB {
	rad := c.H * math.Pi / 180.0
	a := c.C * math.Cos(rad)
	b := c.C * math.Sin(rad)

	l_ := c.L + 0.3963377774*a + 0.2158037573*b
	m_ := c.L - 0.1055613458*a - 0.0638541728*b
	s_ := c.L - 0.0894841775*a - 1.2914855480*b

	l := l_ * l_ * l_
	m := m_ * m_ * m_
	s := s_ * s_ * s_

	return linearRGB{
		R: +4.0767416621*l - 3.3077115913*m + 0.2309699292*s,
		G: -1.2684380046*l + 2.6097574011*m - 0.3413193965*s,
		B: -0.0041960863*l - 0.7034186147*m + 1.7076147010*s,
	}
}

func inGamut(c linearRGB) bool {
	const eps = 1e-6
	return c.R >= -eps && c.R <= 1.0+eps &&
		c.G >= -eps && c.G <= 1.0+eps &&
		c.B >= -eps && c.B <= 1.0+eps
}

// oklchToGamutLinear converts OKLCH to in-gamut linear sRGB by binary-searching
// chroma downward while preserving lightness L and hue H.
func oklchToGamutLinear(c OKLCH) linearRGB {
	if c.L <= 0 {
		return linearRGB{0, 0, 0}
	}
	if c.L >= 1 {
		return linearRGB{1, 1, 1}
	}
	lin := oklchToLinearSRGB(c)
	if inGamut(lin) {
		return clampLinear(lin)
	}
	lo, hi := 0.0, c.C
	for i := 0; i < 18; i++ {
		mid := 0.5 * (lo + hi)
		cand := oklchToLinearSRGB(OKLCH{L: c.L, C: mid, H: c.H})
		if inGamut(cand) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return clampLinear(oklchToLinearSRGB(OKLCH{L: c.L, C: lo, H: c.H}))
}

func clampLinear(c linearRGB) linearRGB {
	return linearRGB{
		R: clamp01(c.R),
		G: clamp01(c.G),
		B: clamp01(c.B),
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// warmthMultiplier returns a linear sRGB white-point multiplier for warmth [0..15]
// mapping 0 -> 6500K (neutral daylight) to 15 -> 2700K (warm amber blue-light filter).
func warmthMultiplier(warmth uint8) (r, g, b float64) {
	t := float64(warmth) / 15.0
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	// Smooth Planckian-inspired attenuation in linear light space:
	// 6500K: (1.00, 1.00, 1.00) -> 2700K: (1.00, 0.80, 0.54)
	r = 1.0
	g = 1.0 - 0.20*math.Pow(t, 1.15)
	b = 1.0 - 0.46*math.Pow(t, 1.05)
	return r, g, b
}

// KelvinForWarmth returns the approximate color temperature in Kelvin for warmth [0..15].
func KelvinForWarmth(warmth uint8) int {
	if warmth > 15 {
		warmth = 15
	}
	return 6500 - int(math.Round(float64(warmth)*(6500.0-2700.0)/15.0))
}

func linearToSRGBChannel(c float64) float64 {
	c = clamp01(c)
	if c <= 0.0031308 {
		return 12.92 * c
	}
	return 1.055*math.Pow(c, 1.0/2.4) - 0.055
}

func srgbToLinearChannel(c float64) float64 {
	c = clamp01(c)
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// ToRGB converts an OKLCH color with warmth white-point shift into an 8-bit sRGB color.
func ToRGB(c OKLCH, warmth uint8) RGB {
	lin := oklchToGamutLinear(c)
	wr, wg, wb := warmthMultiplier(warmth)
	lin.R = clamp01(lin.R * wr)
	lin.G = clamp01(lin.G * wg)
	lin.B = clamp01(lin.B * wb)

	return RGB{
		R: uint8(math.Round(linearToSRGBChannel(lin.R) * 255.0)),
		G: uint8(math.Round(linearToSRGBChannel(lin.G) * 255.0)),
		B: uint8(math.Round(linearToSRGBChannel(lin.B) * 255.0)),
	}
}

// RelativeLuminance computes WCAG 2.1 relative luminance in [0, 1].
func RelativeLuminance(c RGB) float64 {
	r := srgbToLinearChannel(float64(c.R) / 255.0)
	g := srgbToLinearChannel(float64(c.G) / 255.0)
	b := srgbToLinearChannel(float64(c.B) / 255.0)
	return 0.2126*r + 0.7152*g + 0.0722*b
}

// ContrastRatio computes the WCAG 2.1 contrast ratio between two sRGB colors [1..21].
func ContrastRatio(a, b RGB) float64 {
	la := RelativeLuminance(a)
	lb := RelativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}
