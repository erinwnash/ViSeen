package main

import (
	"fmt"
	"strings"

	"github.com/erinwnash/ViSeen/internal/codec"
	"github.com/erinwnash/ViSeen/internal/color"
)

// Preset is a human-friendly, eye-safe template backed by a deterministic State.
type Preset struct {
	Name        string
	Description string
	State       codec.State
}

// Presets are the built-in eye-safe starter templates available as top-level commands
// (e.g., "ViSeen dark", "ViSeen light", "ViSeen sepia", "ViSeen amber").
var Presets = []Preset{
	{
		Name:        "dark",
		Description: "Paper Stone Dark — low-glare warm charcoal (default)",
		State:       codec.State{BgLuminance: 54, Contrast: 8, Warmth: 5, ChromaCap: 8, Palette: 0, CursorStyle: codec.CursorBlock},
	},
	{
		Name:        "light",
		Description: "Paper Stone Light — soft daylight stone, zero harsh white",
		State:       codec.State{BgLuminance: 6, Contrast: 9, Warmth: 4, ChromaCap: 8, Palette: 0, CursorStyle: codec.CursorBar},
	},
	{
		Name:        "sepia",
		Description: "Warm Sepia — book-paper light mode with blue-light filter",
		State:       codec.State{BgLuminance: 10, Contrast: 8, Warmth: 10, ChromaCap: 7, Palette: 1, CursorStyle: codec.CursorBar},
	},
	{
		Name:        "amber",
		Description: "Night Amber — 2700K dark charcoal for late-night sessions",
		State:       codec.State{BgLuminance: 58, Contrast: 8, Warmth: 15, ChromaCap: 7, Palette: 1, CursorStyle: codec.CursorBlock},
	},
	{
		Name:        "forest",
		Description: "Forest Dark — calm green-tinted low-glare dark mode",
		State:       codec.State{BgLuminance: 52, Contrast: 8, Warmth: 6, ChromaCap: 8, Palette: 8, CursorStyle: codec.CursorBlock},
	},
	{
		Name:        "nord",
		Description: "Nordic Slate — cool balanced dark charcoal",
		State:       codec.State{BgLuminance: 50, Contrast: 8, Warmth: 2, ChromaCap: 8, Palette: 4, CursorStyle: codec.CursorBlock},
	},
	{
		Name:        "mono",
		Description: "Monochrome Amber — zero chromatic aberration retro amber",
		State:       codec.State{BgLuminance: 58, Contrast: 9, Warmth: 12, ChromaCap: 9, Palette: 6, CursorStyle: codec.CursorBlock},
	},
}

func lookupPreset(name string) (Preset, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	for _, p := range Presets {
		if p.Name == key {
			return p, true
		}
	}
	return Preset{}, false
}

func cmdPresets() error {
	fmt.Println("ViSeen Built-In Safe Templates (run 'ViSeen <name>' to apply):")
	fmt.Println()
	for _, pr := range Presets {
		pal := color.Generate(pr.State)
		phrase := codec.MustEncode(pr.State)
		mode := "Dark "
		if pal.IsLight {
			mode = "Light"
		}
		fmt.Printf("  %-8s %s  BG:%s FG:%s  WCAG %5.2f:1  %dK  (%s)\n",
			pr.Name, mode, pal.Background.Hex(), pal.Foreground.Hex(), pal.ActualContrast, pal.Kelvin, phrase)
		fmt.Printf("           %s\n", pr.Description)
	}
	return nil
}
