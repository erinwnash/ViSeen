package color

// Harmony defines one of the 32 base palette hue/tint distributions (5-bit index 0..31).
type Harmony struct {
	Name       string
	BgHue      float64
	BgChroma   float64
	FgHue      float64
	FgChroma   float64
	CursorHue  float64
	Monochrome bool
	// Standard 6 ANSI accent hues in OKLCH degrees: Red, Green, Yellow, Blue, Magenta, Cyan.
	AccentHues [6]float64
}

// Harmonies holds all 32 eye-safe base palette harmonies.
var Harmonies = [32]Harmony{
	{
		Name: "Paper Stone", BgHue: 85, BgChroma: 0.008, FgHue: 250, FgChroma: 0.010, CursorHue: 240,
		AccentHues: [6]float64{25, 145, 85, 250, 320, 200},
	},
	{
		Name: "Warm Sepia", BgHue: 70, BgChroma: 0.020, FgHue: 55, FgChroma: 0.020, CursorHue: 45,
		AccentHues: [6]float64{28, 130, 78, 235, 340, 185},
	},
	{
		Name: "Solarized", BgHue: 215, BgChroma: 0.022, FgHue: 195, FgChroma: 0.015, CursorHue: 195,
		AccentHues: [6]float64{25, 120, 82, 245, 335, 190},
	},
	{
		Name: "Gruvbox", BgHue: 65, BgChroma: 0.015, FgHue: 75, FgChroma: 0.018, CursorHue: 55,
		AccentHues: [6]float64{26, 125, 80, 220, 345, 165},
	},
	{
		Name: "Nord", BgHue: 255, BgChroma: 0.018, FgHue: 245, FgChroma: 0.010, CursorHue: 210,
		AccentHues: [6]float64{20, 135, 85, 248, 325, 210},
	},
	{
		Name: "Forest", BgHue: 145, BgChroma: 0.016, FgHue: 105, FgChroma: 0.014, CursorHue: 135,
		AccentHues: [6]float64{24, 140, 88, 225, 330, 175},
	},
	{
		Name: "Monochrome Amber", BgHue: 65, BgChroma: 0.018, FgHue: 72, FgChroma: 0.065, CursorHue: 75,
		Monochrome: true, AccentHues: [6]float64{62, 70, 78, 66, 58, 74},
	},
	{
		Name: "Slate", BgHue: 240, BgChroma: 0.012, FgHue: 230, FgChroma: 0.008, CursorHue: 220,
		AccentHues: [6]float64{22, 150, 86, 255, 315, 205},
	},
	{
		Name: "Everforest", BgHue: 155, BgChroma: 0.014, FgHue: 80, FgChroma: 0.016, CursorHue: 130,
		AccentHues: [6]float64{22, 132, 84, 215, 340, 170},
	},
	{
		Name: "Rose Pine", BgHue: 290, BgChroma: 0.020, FgHue: 270, FgChroma: 0.012, CursorHue: 355,
		AccentHues: [6]float64{12, 175, 76, 230, 305, 195},
	},
	{
		Name: "Kanagawa", BgHue: 265, BgChroma: 0.016, FgHue: 82, FgChroma: 0.018, CursorHue: 72,
		AccentHues: [6]float64{20, 138, 82, 248, 315, 195},
	},
	{
		Name: "Tokyo Night", BgHue: 268, BgChroma: 0.022, FgHue: 255, FgChroma: 0.016, CursorHue: 225,
		AccentHues: [6]float64{18, 142, 78, 258, 305, 210},
	},
	{
		Name: "Catppuccin", BgHue: 272, BgChroma: 0.020, FgHue: 260, FgChroma: 0.014, CursorHue: 25,
		AccentHues: [6]float64{16, 144, 85, 252, 318, 192},
	},
	{
		Name: "Soft Dracula", BgHue: 280, BgChroma: 0.018, FgHue: 260, FgChroma: 0.008, CursorHue: 315,
		AccentHues: [6]float64{20, 148, 92, 265, 330, 205},
	},
	{
		Name: "Modus Neutral", BgHue: 0, BgChroma: 0.000, FgHue: 0, FgChroma: 0.000, CursorHue: 250,
		AccentHues: [6]float64{24, 145, 84, 255, 320, 200},
	},
	{
		Name: "Parchment Ink", BgHue: 78, BgChroma: 0.016, FgHue: 260, FgChroma: 0.012, CursorHue: 32,
		AccentHues: [6]float64{28, 138, 76, 245, 332, 192},
	},
	{
		Name: "Desert Sand", BgHue: 68, BgChroma: 0.022, FgHue: 45, FgChroma: 0.016, CursorHue: 38,
		AccentHues: [6]float64{30, 128, 78, 228, 345, 182},
	},
	{
		Name: "Moss & Bark", BgHue: 120, BgChroma: 0.016, FgHue: 75, FgChroma: 0.015, CursorHue: 118,
		AccentHues: [6]float64{28, 130, 82, 220, 335, 168},
	},
	{
		Name: "Oceanic", BgHue: 225, BgChroma: 0.022, FgHue: 210, FgChroma: 0.012, CursorHue: 195,
		AccentHues: [6]float64{22, 152, 85, 240, 312, 198},
	},
	{
		Name: "Copper Oxide", BgHue: 185, BgChroma: 0.018, FgHue: 60, FgChroma: 0.018, CursorHue: 42,
		AccentHues: [6]float64{32, 158, 78, 232, 338, 188},
	},
	{
		Name: "Lavender Mist", BgHue: 295, BgChroma: 0.016, FgHue: 280, FgChroma: 0.012, CursorHue: 295,
		AccentHues: [6]float64{14, 150, 84, 260, 310, 205},
	},
	{
		Name: "Terracotta", BgHue: 42, BgChroma: 0.018, FgHue: 50, FgChroma: 0.014, CursorHue: 36,
		AccentHues: [6]float64{26, 134, 78, 235, 348, 182},
	},
	{
		Name: "Kyoto Bamboo", BgHue: 112, BgChroma: 0.015, FgHue: 95, FgChroma: 0.012, CursorHue: 115,
		AccentHues: [6]float64{25, 136, 86, 228, 326, 178},
	},
	{
		Name: "Charcoal Ink", BgHue: 250, BgChroma: 0.005, FgHue: 240, FgChroma: 0.004, CursorHue: 205,
		AccentHues: [6]float64{24, 146, 84, 248, 322, 200},
	},
	{
		Name: "Sage Tea", BgHue: 148, BgChroma: 0.014, FgHue: 135, FgChroma: 0.010, CursorHue: 145,
		AccentHues: [6]float64{24, 142, 84, 230, 325, 185},
	},
	{
		Name: "Nordic Frost", BgHue: 230, BgChroma: 0.014, FgHue: 225, FgChroma: 0.008, CursorHue: 200,
		AccentHues: [6]float64{18, 152, 86, 242, 318, 208},
	},
	{
		Name: "Dusk Violet", BgHue: 285, BgChroma: 0.020, FgHue: 275, FgChroma: 0.012, CursorHue: 300,
		AccentHues: [6]float64{16, 146, 80, 262, 315, 202},
	},
	{
		Name: "Ochre Clay", BgHue: 74, BgChroma: 0.020, FgHue: 62, FgChroma: 0.016, CursorHue: 68,
		AccentHues: [6]float64{28, 126, 80, 230, 342, 180},
	},
	{
		Name: "Graphite", BgHue: 220, BgChroma: 0.004, FgHue: 220, FgChroma: 0.004, CursorHue: 80,
		Monochrome: true, AccentHues: [6]float64{220, 220, 220, 220, 220, 220},
	},
	{
		Name: "Phosphor Green", BgHue: 145, BgChroma: 0.016, FgHue: 145, FgChroma: 0.065, CursorHue: 145,
		Monochrome: true, AccentHues: [6]float64{140, 145, 150, 142, 148, 145},
	},
	{
		Name: "Espresso", BgHue: 48, BgChroma: 0.018, FgHue: 65, FgChroma: 0.016, CursorHue: 52,
		AccentHues: [6]float64{26, 134, 80, 234, 340, 186},
	},
	{
		Name: "Deep Sea", BgHue: 235, BgChroma: 0.024, FgHue: 205, FgChroma: 0.014, CursorHue: 185,
		AccentHues: [6]float64{20, 156, 86, 245, 315, 195},
	},
}
