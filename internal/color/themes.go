package color

// Harmony defines one of the 16 base accent/tint distributions (4-bit index 0..15).
type Harmony struct {
	Name       string
	BgHue      float64
	BgChroma   float64
	FgHue      float64
	FgChroma   float64
	Monochrome bool
	// Standard 6 ANSI accent hues in OKLCH degrees: Red, Green, Yellow, Blue, Magenta, Cyan.
	AccentHues [6]float64
}

// Harmonies holds all 16 eye-safe base palette harmonies.
var Harmonies = [16]Harmony{
	{
		Name: "Paper Stone", BgHue: 85, BgChroma: 0.008, FgHue: 250, FgChroma: 0.010,
		AccentHues: [6]float64{25, 145, 85, 250, 320, 200},
	},
	{
		Name: "Warm Sepia", BgHue: 70, BgChroma: 0.020, FgHue: 55, FgChroma: 0.020,
		AccentHues: [6]float64{28, 130, 78, 235, 340, 185},
	},
	{
		Name: "Solarized", BgHue: 215, BgChroma: 0.020, FgHue: 195, FgChroma: 0.015,
		AccentHues: [6]float64{25, 120, 82, 245, 335, 190},
	},
	{
		Name: "Gruvbox", BgHue: 65, BgChroma: 0.015, FgHue: 75, FgChroma: 0.018,
		AccentHues: [6]float64{26, 125, 80, 220, 345, 165},
	},
	{
		Name: "Nord", BgHue: 255, BgChroma: 0.018, FgHue: 245, FgChroma: 0.010,
		AccentHues: [6]float64{20, 135, 85, 248, 325, 210},
	},
	{
		Name: "Forest", BgHue: 145, BgChroma: 0.016, FgHue: 105, FgChroma: 0.014,
		AccentHues: [6]float64{24, 140, 88, 225, 330, 175},
	},
	{
		Name: "Monochrome Amber", BgHue: 65, BgChroma: 0.018, FgHue: 72, FgChroma: 0.065,
		Monochrome: true, AccentHues: [6]float64{62, 70, 78, 66, 58, 74},
	},
	{
		Name: "Slate", BgHue: 240, BgChroma: 0.012, FgHue: 230, FgChroma: 0.008,
		AccentHues: [6]float64{22, 150, 86, 255, 315, 205},
	},
	{
		Name: "Everforest", BgHue: 155, BgChroma: 0.014, FgHue: 80, FgChroma: 0.016,
		AccentHues: [6]float64{22, 132, 84, 215, 340, 170},
	},
	{
		Name: "Rose Pine", BgHue: 290, BgChroma: 0.018, FgHue: 270, FgChroma: 0.012,
		AccentHues: [6]float64{12, 175, 76, 230, 305, 195},
	},
	{
		Name: "Kanagawa", BgHue: 265, BgChroma: 0.016, FgHue: 82, FgChroma: 0.018,
		AccentHues: [6]float64{20, 138, 82, 248, 315, 195},
	},
	{
		Name: "Tokyo Night", BgHue: 268, BgChroma: 0.020, FgHue: 255, FgChroma: 0.016,
		AccentHues: [6]float64{18, 142, 78, 258, 305, 210},
	},
	{
		Name: "Catppuccin", BgHue: 272, BgChroma: 0.018, FgHue: 260, FgChroma: 0.014,
		AccentHues: [6]float64{16, 144, 85, 252, 318, 192},
	},
	{
		Name: "Sage Tea", BgHue: 148, BgChroma: 0.014, FgHue: 135, FgChroma: 0.010,
		AccentHues: [6]float64{24, 142, 84, 230, 325, 185},
	},
	{
		Name: "Phosphor Green", BgHue: 145, BgChroma: 0.016, FgHue: 145, FgChroma: 0.065,
		Monochrome: true, AccentHues: [6]float64{140, 145, 150, 142, 148, 145},
	},
	{
		Name: "Graphite", BgHue: 220, BgChroma: 0.004, FgHue: 220, FgChroma: 0.004,
		Monochrome: true, AccentHues: [6]float64{220, 220, 220, 220, 220, 220},
	},
}
