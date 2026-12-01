package main

import (
	"fmt"
	"strings"

	"github.com/erinwnash/ViSeen/internal/codec"
	"github.com/erinwnash/ViSeen/internal/color"
)

// Preset is an evidence-based eye-safe template backed by a deterministic 3-word State.
type Preset struct {
	Name        string
	Description string
	State       codec.State
}

// Presets are the 7 evidence-based eye-strain-reduction templates:
//   - Positive polarity lights (1..3): smaller pupil, sharper focus, zero #FFFFFF glare
//   - Elevated mid-dark themes (4..7): zero near-black halation/blooming, capped chroma
var Presets = []Preset{
	{
		Name:        "paper",
		Description: "Daylight Paper — matte stone, zero #FFFFFF glare (5200K)",
		State:       codec.State{BgLuminance: 5, Contrast: 3, Warmth: 5, ChromaCap: 3, Palette: 0, CursorStyle: codec.CursorBar},
	},
	{
		Name:        "sepia",
		Description: "Warm Parchment — book-paper light with 4000K blue filter",
		State:       codec.State{BgLuminance: 7, Contrast: 3, Warmth: 10, ChromaCap: 3, Palette: 1, CursorStyle: codec.CursorBar},
	},
	{
		Name:        "sage",
		Description: "Soft Sage — 555nm low-fatigue green-tinted paper (5000K)",
		State:       codec.State{BgLuminance: 8, Contrast: 3, Warmth: 6, ChromaCap: 3, Palette: 13, CursorStyle: codec.CursorBar},
	},
	{
		Name:        "slate",
		Description: "Elevated Slate — mid-dark charcoal, no near-black halation",
		State:       codec.State{BgLuminance: 17, Contrast: 3, Warmth: 4, ChromaCap: 3, Palette: 7, CursorStyle: codec.CursorBlock},
	},
	{
		Name:        "dusk",
		Description: "Warm Charcoal — elevated warm dark for evening work (4200K)",
		State:       codec.State{BgLuminance: 18, Contrast: 3, Warmth: 9, ChromaCap: 3, Palette: 3, CursorStyle: codec.CursorBlock},
	},
	{
		Name:        "forest",
		Description: "Elevated Moss — muted pine dark, low chromatic aberration",
		State:       codec.State{BgLuminance: 18, Contrast: 3, Warmth: 6, ChromaCap: 3, Palette: 8, CursorStyle: codec.CursorBlock},
	},
	{
		Name:        "amber",
		Description: "Night Amber — elevated 2700K monochrome, melatonin-safe",
		State:       codec.State{BgLuminance: 19, Contrast: 3, Warmth: 15, ChromaCap: 3, Palette: 6, CursorStyle: codec.CursorBlock},
	},
}

func lookupPreset(name string) (Preset, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	// Friendly aliases
	switch key {
	case "light":
		key = "paper"
	case "dark":
		key = "dusk"
	case "mono":
		key = "amber"
	}
	for _, p := range Presets {
		if p.Name == key {
			return p, true
		}
	}
	return Preset{}, false
}

func cmdPresets() error {
	fmt.Println("ViSeen Evidence-Based Safe Templates (run 'ViSeen --<name>' to apply):")
	fmt.Println()
	for i, pr := range Presets {
		pal := color.Generate(pr.State)
		phrase := codec.MustEncode(pr.State)
		mode := "Dark "
		if pal.IsLight {
			mode = "Light"
		}
		fmt.Printf("  %d. --%-7s %s  BG:%s FG:%s  WCAG %5.2f:1  %dK  (%s)\n",
			i+1, pr.Name, mode, pal.Background.Hex(), pal.Foreground.Hex(), pal.ActualContrast, pal.Kelvin, phrase)
		fmt.Printf("               %s\n", pr.Description)
	}
	return nil
}
