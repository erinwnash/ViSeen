package codec

import "fmt"

// Parameter bounds for the 25-bit packed state schema.
const (
	MaxBgLuminance = 63 // 6 bits: 0..63 (0 = light paper L*~93, 63 = dark charcoal L*~12)
	MaxContrast    = 15 // 4 bits: 0..15 (5.5:1 .. 14.0:1)
	MaxWarmth      = 15 // 4 bits: 0..15 (6500K .. 2700K)
	MaxChromaCap   = 15 // 4 bits: 0..15 (OKLCH chroma cap)
	MaxPalette     = 31 // 5 bits: 0..31 (32 base palette harmonies)
	MaxCursorStyle = 3  // 2 bits: 0..3 (Default, Block, Bar, Underline)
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

// State holds the 25-bit eye-safe terminal configuration parameters.
type State struct {
	BgLuminance uint8       // 0..63 (6 bits, bits 0..5)
	Contrast    uint8       // 0..15 (4 bits, bits 6..9)
	Warmth      uint8       // 0..15 (4 bits, bits 10..13)
	ChromaCap   uint8       // 0..15 (4 bits, bits 14..17)
	Palette     uint8       // 0..31 (5 bits, bits 18..22)
	CursorStyle CursorStyle // 0..3  (2 bits, bits 23..24)
}

// DefaultState returns a comfortable, low-glare dark charcoal starting configuration.
func DefaultState() State {
	return State{
		BgLuminance: 54,
		Contrast:    8,
		Warmth:      5,
		ChromaCap:   8,
		Palette:     0,
		CursorStyle: CursorBlock,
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
	if s.CursorStyle > MaxCursorStyle {
		return fmt.Errorf("cursor style %d out of range [0..%d]", s.CursorStyle, MaxCursorStyle)
	}
	return nil
}

// Pack serializes the State into a 25-bit payload stored in a uint32.
func (s State) Pack() uint32 {
	var v uint32
	v |= uint32(s.BgLuminance&0x3F) << 0
	v |= uint32(s.Contrast&0x0F) << 6
	v |= uint32(s.Warmth&0x0F) << 10
	v |= uint32(s.ChromaCap&0x0F) << 14
	v |= uint32(s.Palette&0x1F) << 18
	v |= uint32(s.CursorStyle&0x03) << 23
	return v
}

// Unpack deserializes a 25-bit payload into a State.
func Unpack(v uint32) State {
	return State{
		BgLuminance: uint8((v >> 0) & 0x3F),
		Contrast:    uint8((v >> 6) & 0x0F),
		Warmth:      uint8((v >> 10) & 0x0F),
		ChromaCap:   uint8((v >> 14) & 0x0F),
		Palette:     uint8((v >> 18) & 0x1F),
		CursorStyle: CursorStyle((v >> 23) & 0x03),
	}
}
