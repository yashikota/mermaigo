package mermaid

import (
	"testing"
)

func TestThemeNames(t *testing.T) {
	names := ThemeNames()

	if len(names) == 0 {
		t.Error("ThemeNames() should return at least one theme")
	}

	// Check that all expected themes are present
	expectedThemes := []string{
		"zinc-dark",
		"tokyo-night",
		"catppuccin-mocha",
		"nord",
		"dracula",
		"github-light",
		"github-dark",
		"solarized-light",
		"solarized-dark",
		"one-dark",
	}

	nameSet := make(map[string]bool)
	for _, name := range names {
		nameSet[name] = true
	}

	for _, expected := range expectedThemes {
		if !nameSet[expected] {
			t.Errorf("ThemeNames() should contain %q", expected)
		}
	}
}

func TestGetTheme_ValidTheme(t *testing.T) {
	theme := GetTheme("tokyo-night")

	if theme.Bg != "#1a1b26" {
		t.Errorf("tokyo-night background should be #1a1b26, got %s", theme.Bg)
	}
	if theme.Fg != "#a9b1d6" {
		t.Errorf("tokyo-night foreground should be #a9b1d6, got %s", theme.Fg)
	}
}

func TestGetTheme_InvalidTheme(t *testing.T) {
	// Invalid theme should return default colors
	theme := GetTheme("nonexistent-theme")
	defaults := DefaultColors()

	if theme.Bg != defaults.Bg {
		t.Errorf("Invalid theme should return default background, got %s, want %s", theme.Bg, defaults.Bg)
	}
	if theme.Fg != defaults.Fg {
		t.Errorf("Invalid theme should return default foreground, got %s, want %s", theme.Fg, defaults.Fg)
	}
}

func TestDefaultColors(t *testing.T) {
	defaults := DefaultColors()

	// Default should be a light theme (white or light background)
	if defaults.Bg == "" {
		t.Error("Default background should not be empty")
	}
	if defaults.Fg == "" {
		t.Error("Default foreground should not be empty")
	}
}

func TestThemes_AllHaveRequiredFields(t *testing.T) {
	for name, theme := range Themes {
		t.Run(name, func(t *testing.T) {
			if theme.Bg == "" {
				t.Errorf("Theme %s should have background color", name)
			}
			if theme.Fg == "" {
				t.Errorf("Theme %s should have foreground color", name)
			}
		})
	}
}

func TestThemes_ColorsAreValidHex(t *testing.T) {
	isValidHex := func(color string) bool {
		if len(color) != 7 || color[0] != '#' {
			return false
		}
		for _, c := range color[1:] {
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
		return true
	}

	for name, theme := range Themes {
		t.Run(name, func(t *testing.T) {
			if !isValidHex(theme.Bg) {
				t.Errorf("Theme %s has invalid background hex color: %s", name, theme.Bg)
			}
			if !isValidHex(theme.Fg) {
				t.Errorf("Theme %s has invalid foreground hex color: %s", name, theme.Fg)
			}
			// Optional colors
			if theme.Line != "" && !isValidHex(theme.Line) {
				t.Errorf("Theme %s has invalid line hex color: %s", name, theme.Line)
			}
			if theme.Accent != "" && !isValidHex(theme.Accent) {
				t.Errorf("Theme %s has invalid accent hex color: %s", name, theme.Accent)
			}
			if theme.Muted != "" && !isValidHex(theme.Muted) {
				t.Errorf("Theme %s has invalid muted hex color: %s", name, theme.Muted)
			}
		})
	}
}

func TestGetTheme_AllThemes(t *testing.T) {
	names := ThemeNames()

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			theme := GetTheme(name)

			// Should return the exact theme, not defaults
			expected := Themes[name]
			if theme.Bg != expected.Bg {
				t.Errorf("GetTheme(%s) background mismatch: got %s, want %s", name, theme.Bg, expected.Bg)
			}
			if theme.Fg != expected.Fg {
				t.Errorf("GetTheme(%s) foreground mismatch: got %s, want %s", name, theme.Fg, expected.Fg)
			}
		})
	}
}

func TestThemes_DarkAndLightVariants(t *testing.T) {
	// Verify that dark/light variants are properly differentiated
	darkLightPairs := []struct {
		dark  string
		light string
	}{
		{"tokyo-night", "tokyo-night-light"},
		{"nord", "nord-light"},
		{"github-dark", "github-light"},
		{"solarized-dark", "solarized-light"},
	}

	for _, pair := range darkLightPairs {
		t.Run(pair.dark+"_vs_"+pair.light, func(t *testing.T) {
			dark := GetTheme(pair.dark)
			light := GetTheme(pair.light)

			// Dark themes should have darker backgrounds
			if dark.Bg == light.Bg {
				t.Errorf("%s and %s should have different backgrounds", pair.dark, pair.light)
			}
		})
	}
}
