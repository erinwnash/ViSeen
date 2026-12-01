package codec

import "fmt"

// Parameter bounds for the 31-bit packed state schema (+ 8-bit CRC = 39 bits = 3 x 13-bit words).
const (
	MaxBgLuminance = 31 // 5 bits: 0..15 light paper/stone, 16..31 elevated dark charcoal
	MaxContrast    = 7  // 3 bits: 0..7  (5.5:1 .. 14.0:1 WCAG)
	MaxWarmth      = 15 // 4 bits: 0..15 (6500K .. 2700K)
	MaxChromaCap   = 7  // 3 bits: 0..7  (OKLCH chroma cap 0.00 .. 0.16)
	MaxPalette     = 15 // 4 bits: 0..15 (16 base accent harmonies)
	MaxBgHueOffset = 31 // 5 bits: 0..31 (0 = theme default, 1..31 = 11.25 deg rotation steps)
	MaxFgHueOffset = 31 // 5 bits: 0..31 (0 = theme default, 1..31 = 11.25 deg rotation steps)
	MaxCursorStyle = 3  // 2 bits: 0..3  (Default, Block, Bar, Underline)
)

// CursorStyle defines DECSCUSR cursor shapes.
type CursorStyle uint8

const (
	CursorDefault   CursorStyle = 0
	CursorBlock     CursorStyle = 1 // Steady block (\x1b[2 q)
	CursorBar       CursorStyle = 2 // Steady bar (\x1b[6 q)
	CursorUnderline CursorStyle = 3 // Steady underline (\x1b[4 q)
)

// String returns a human-readable label for CursorStyle.
func (c CursorStyle) String() string {
	switch c {
	case CursorDefault:
		return "Default"
	case CursorBlock:
		return "Steady Block"
	case CursorBar:
		return "Steady Bar"
	case CursorUnderline:
		return "Steady Underline"
	default:
		return "Default"
	}
}

// State holds the 31-bit eye-safe terminal configuration parameters.
type State struct {
	BgLuminance uint8       // 0..31 (5 bits, bits 0..4)
	Contrast    uint8       // 0..7  (3 bits, bits 5..7)
	Warmth      uint8       // 0..15 (4 bits, bits 8..11)
	ChromaCap   uint8       // 0..7  (3 bits, bits 12..14)
	Palette     uint8       // 0..15 (4 bits, bits 15..18)
	BgHueOffset uint8       // 0..31 (5 bits, bits 19..23)
	FgHueOffset uint8       // 0..31 (5 bits, bits 24..28)
	CursorStyle CursorStyle // 0..3  (2 bits, bits 29..30)
}

// DefaultState returns the Daylight Paper positive-polarity eye-safe default.
func DefaultState() State {
	return State{
		BgLuminance: 5,
		Contrast:    3,
		Warmth:      5,
		ChromaCap:   3,
		Palette:     0,
		BgHueOffset: 0,
		FgHueOffset: 0,
		CursorStyle: CursorBar,
	}
}

// Validate checks that every field is within its bit-width bounds.
func (s State) Validate() error {
	if s.BgLuminance > MaxBgLuminance {
		return fmt.Errorf("bg luminance %d out of range [0..%d]", s.BgLuminance, MaxBgLuminance)
	}
	if s.Contrast > MaxContrast {
		return fmt.Errorf("contrast %d out of range [0..%d]", s.Contrast, MaxContrast)
	}
	if s.Warmth > MaxWarmth {
		return fmt.Errorf("warmth %d out of range [0..%d]", s.Warmth, MaxWarmth)
	}
	if s.ChromaCap > MaxChromaCap {
		return fmt.Errorf("chroma cap %d out of range [0..%d]", s.ChromaCap, MaxChromaCap)
	}
	if s.Palette > MaxPalette {
		return fmt.Errorf("palette %d out of range [0..%d]", s.Palette, MaxPalette)
	}
	if s.BgHueOffset > MaxBgHueOffset {
		return fmt.Errorf("bg hue offset %d out of range [0..%d]", s.BgHueOffset, MaxBgHueOffset)
	}
	if s.FgHueOffset > MaxFgHueOffset {
		return fmt.Errorf("fg hue offset %d out of range [0..%d]", s.FgHueOffset, MaxFgHueOffset)
	}
	if s.CursorStyle > MaxCursorStyle {
		return fmt.Errorf("cursor style %d out of range [0..%d]", s.CursorStyle, MaxCursorStyle)
	}
	return nil
}

// Pack serializes the State into a 31-bit payload stored in a uint32.
func (s State) Pack() uint32 {
	var v uint32
	v |= uint32(s.BgLuminance&0x1F) << 0
	v |= uint32(s.Contrast&0x07) << 5
	v |= uint32(s.Warmth&0x0F) << 8
	v |= uint32(s.ChromaCap&0x07) << 12
	v |= uint32(s.Palette&0x0F) << 15
	v |= uint32(s.BgHueOffset&0x1F) << 19
	v |= uint32(s.FgHueOffset&0x1F) << 24
	v |= uint32(s.CursorStyle&0x03) << 29
	return v
}

// Unpack deserializes a 31-bit payload into a State.
func Unpack(v uint32) State {
	return State{
		BgLuminance: uint8((v >> 0) & 0x1F),
		Contrast:    uint8((v >> 5) & 0x07),
		Warmth:      uint8((v >> 8) & 0x0F),
		ChromaCap:   uint8((v >> 12) & 0x07),
		Palette:     uint8((v >> 15) & 0x0F),
		BgHueOffset: uint8((v >> 19) & 0x1F),
		FgHueOffset: uint8((v >> 24) & 0x1F),
		CursorStyle: CursorStyle((v >> 29) & 0x03),
	}
}
