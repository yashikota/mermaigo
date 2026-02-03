package mermaid

// Re-export theme types and functions from the types package.
import "github.com/yashikota/mermaigo/pkg/mermaid/types"

// ============================================================================
// Theme types — re-exported from types package
// ============================================================================

// DiagramColors represents the color configuration for a diagram.
type DiagramColors = types.DiagramColors

// DefaultColors returns the default color configuration (zinc light).
var DefaultColors = types.DefaultColors

// MixWeights contains the color-mix() percentages for derived variables.
var MixWeights = types.MixWeights

// BuildStyleBlock generates the CSS style block for the SVG.
var BuildStyleBlock = types.BuildStyleBlock

// SVGOpenTag generates the opening SVG tag with CSS variables.
var SVGOpenTag = types.SVGOpenTag

// ============================================================================
// Well-known theme palettes
// ============================================================================

// Themes contains curated color palettes for popular editor themes.
var Themes = map[string]DiagramColors{
	"zinc-dark": {
		Bg: "#18181B", Fg: "#FAFAFA",
	},
	"tokyo-night": {
		Bg: "#1a1b26", Fg: "#a9b1d6",
		Line: "#3d59a1", Accent: "#7aa2f7", Muted: "#565f89",
	},
	"tokyo-night-storm": {
		Bg: "#24283b", Fg: "#a9b1d6",
		Line: "#3d59a1", Accent: "#7aa2f7", Muted: "#565f89",
	},
	"tokyo-night-light": {
		Bg: "#d5d6db", Fg: "#343b58",
		Line: "#34548a", Accent: "#34548a", Muted: "#9699a3",
	},
	"catppuccin-mocha": {
		Bg: "#1e1e2e", Fg: "#cdd6f4",
		Line: "#585b70", Accent: "#cba6f7", Muted: "#6c7086",
	},
	"catppuccin-latte": {
		Bg: "#eff1f5", Fg: "#4c4f69",
		Line: "#9ca0b0", Accent: "#8839ef", Muted: "#9ca0b0",
	},
	"nord": {
		Bg: "#2e3440", Fg: "#d8dee9",
		Line: "#4c566a", Accent: "#88c0d0", Muted: "#616e88",
	},
	"nord-light": {
		Bg: "#eceff4", Fg: "#2e3440",
		Line: "#aab1c0", Accent: "#5e81ac", Muted: "#7b88a1",
	},
	"dracula": {
		Bg: "#282a36", Fg: "#f8f8f2",
		Line: "#6272a4", Accent: "#bd93f9", Muted: "#6272a4",
	},
	"github-light": {
		Bg: "#ffffff", Fg: "#1f2328",
		Line: "#d1d9e0", Accent: "#0969da", Muted: "#59636e",
	},
	"github-dark": {
		Bg: "#0d1117", Fg: "#e6edf3",
		Line: "#3d444d", Accent: "#4493f8", Muted: "#9198a1",
	},
	"solarized-light": {
		Bg: "#fdf6e3", Fg: "#657b83",
		Line: "#93a1a1", Accent: "#268bd2", Muted: "#93a1a1",
	},
	"solarized-dark": {
		Bg: "#002b36", Fg: "#839496",
		Line: "#586e75", Accent: "#268bd2", Muted: "#586e75",
	},
	"one-dark": {
		Bg: "#282c34", Fg: "#abb2bf",
		Line: "#4b5263", Accent: "#c678dd", Muted: "#5c6370",
	},
}

// ThemeNames returns a list of all available theme names.
func ThemeNames() []string {
	names := make([]string, 0, len(Themes))
	for name := range Themes {
		names = append(names, name)
	}
	return names
}

// GetTheme returns the colors for a named theme, or default colors if not found.
func GetTheme(name string) DiagramColors {
	if theme, ok := Themes[name]; ok {
		return theme
	}
	return DefaultColors()
}
