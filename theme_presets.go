package gocuikit

import (
	"maps"
	"slices"
)

// Built-in themes, from the palettes their authors publish. Selected lines
// use the palette's selection or surface colour; borders, hints and text
// follow the lazygit themes of the same projects where those exist. These
// presets need a terminal with 24-bit colour (gocui.OutputTrue).
var themePresets = map[string]ThemeConfig{
	// Catppuccin, https://catppuccin.com/palette
	"catppuccin-latte":     catppuccin("#1e66f5", "#6c6f85", "#ccd0da", "#4c4f69", "#d20f39", "#04a5e5"),
	"catppuccin-frappe":    catppuccin("#8caaee", "#a5adce", "#414559", "#c6d0f5", "#e78284", "#99d1db"),
	"catppuccin-macchiato": catppuccin("#8aadf4", "#a5adcb", "#363a4f", "#cad3f5", "#ed8796", "#91d7e3"),
	"catppuccin-mocha":     catppuccin("#89b4fa", "#a6adc8", "#313244", "#cdd6f4", "#f38ba8", "#89dceb"),

	// Tokyo Night, https://github.com/folke/tokyonight.nvim
	"tokyonight":       tokyonight("#ff9e64", "#27a1b9", "#7aa2f7", "#283457", "#c0caf5", "#f7768e", "#7dcfff"),
	"tokyonight-storm": tokyonight("#ff9e64", "#29a4bd", "#7aa2f7", "#2e3c64", "#c0caf5", "#f7768e", "#7dcfff"),
	"tokyonight-moon":  tokyonight("#ff966c", "#589ed7", "#82aaff", "#2d3f76", "#c8d3f5", "#ff757f", "#86e1fc"),
	"tokyonight-day":   tokyonight("#b15c00", "#4094a3", "#2e7de9", "#b7c1e3", "#3760bf", "#f52a65", "#007197"),

	// Dracula, https://draculatheme.com/contribute
	"dracula": {
		ActiveBorderColor:   []string{"#bd93f9", "bold"},
		InactiveBorderColor: []string{"#6272a4"},
		OptionsTextColor:    []string{"#8be9fd"},
		SelectedLineBgColor: []string{"#44475a"},
		DefaultFgColor:      []string{"#f8f8f2"},
		DangerColor:         []string{"#ff5555"},
		CommandColor:        []string{"#50fa7b"},
	},

	// Gruvbox (dark, medium contrast), https://github.com/morhetz/gruvbox
	"gruvbox-dark": {
		ActiveBorderColor:   []string{"#fabd2f", "bold"},
		InactiveBorderColor: []string{"#928374"},
		OptionsTextColor:    []string{"#83a598"},
		SelectedLineBgColor: []string{"#3c3836"},
		DefaultFgColor:      []string{"#ebdbb2"},
		DangerColor:         []string{"#fb4934"},
		CommandColor:        []string{"#8ec07c"},
	},

	// Nord, https://www.nordtheme.com/docs/colors-and-palettes
	"nord": {
		ActiveBorderColor:   []string{"#88c0d0", "bold"},
		InactiveBorderColor: []string{"#4c566a"},
		OptionsTextColor:    []string{"#81a1c1"},
		SelectedLineBgColor: []string{"#434c5e"},
		DefaultFgColor:      []string{"#d8dee9"},
		DangerColor:         []string{"#bf616a"},
		CommandColor:        []string{"#8fbcbb"},
	},
}

func catppuccin(blue, subtext0, surface0, text, red, sky string) ThemeConfig {
	return ThemeConfig{
		ActiveBorderColor:   []string{blue, "bold"},
		InactiveBorderColor: []string{subtext0},
		OptionsTextColor:    []string{blue},
		SelectedLineBgColor: []string{surface0},
		DefaultFgColor:      []string{text},
		DangerColor:         []string{red},
		CommandColor:        []string{sky},
	}
}

func tokyonight(orange, border, blue, visual, fg, red, cyan string) ThemeConfig {
	return ThemeConfig{
		ActiveBorderColor:   []string{orange, "bold"},
		InactiveBorderColor: []string{border},
		OptionsTextColor:    []string{blue},
		SelectedLineBgColor: []string{visual},
		DefaultFgColor:      []string{fg},
		DangerColor:         []string{red},
		CommandColor:        []string{cyan},
	}
}

// ThemeNames returns the names of the built-in themes, sorted.
func ThemeNames() []string { return slices.Sorted(maps.Keys(themePresets)) }

// ThemePreset returns the built-in theme with the given name as a config,
// to start an app's own theme from or to show in its documentation. The
// returned config is a copy.
func ThemePreset(name string) (ThemeConfig, bool) {
	p, ok := themePresets[name]
	if !ok {
		return ThemeConfig{}, false
	}
	return ThemeConfig{}.Merge(p), true
}
