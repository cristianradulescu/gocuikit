package gocuikit

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/jesseduffield/gocui"
)

// ThemeConfig is the theme as a config file holds it, in the format of
// lazygit's gui.theme: each key lists colour and attribute names.
//
//	theme:
//	  activeBorderColor: [green, bold]
//	  selectedLineBgColor: [blue]
//	  optionsTextColor: ["#5f87af"]
//
// Colours are default, black, red, green, yellow, blue, magenta, cyan,
// white, a 256-colour index ("0" to "255") or "#rrggbb". Attributes are
// bold, dim, italic, underline, blink, reverse and strikethrough. In the
// keys ending in BgColor the colour is the background, in the others the
// foreground. A key left out keeps the default: the Preset's when one is
// named, else DefaultTheme's.
//
// The struct has yaml, json and toml tags, so an app decodes it with
// whatever library reads its own config file, embedding it in its config
// struct; an app adds its own colour keys next to it and parses them with
// ParseStyle or ParseBgStyle.
type ThemeConfig struct {
	// Preset names a built-in theme (ThemeNames) that the other keys
	// override, e.g. "catppuccin-mocha".
	Preset string `yaml:"preset,omitempty" json:"preset,omitempty" toml:"preset,omitempty"`
	// ActiveBorderColor is the frame and title of the focused view.
	ActiveBorderColor []string `yaml:"activeBorderColor,omitempty" json:"activeBorderColor,omitempty" toml:"activeBorderColor,omitempty"`
	// InactiveBorderColor is the frame and title of the other views.
	InactiveBorderColor []string `yaml:"inactiveBorderColor,omitempty" json:"inactiveBorderColor,omitempty" toml:"inactiveBorderColor,omitempty"`
	// OptionsTextColor is for key hints (Theme.Options; apps apply it).
	OptionsTextColor []string `yaml:"optionsTextColor,omitempty" json:"optionsTextColor,omitempty" toml:"optionsTextColor,omitempty"`
	// SelectedLineBgColor is the selected line of a focused view and the
	// selected choice of a Dialog.
	SelectedLineBgColor []string `yaml:"selectedLineBgColor,omitempty" json:"selectedLineBgColor,omitempty" toml:"selectedLineBgColor,omitempty"`
	// InactiveViewSelectedLineBgColor is the selected line of a view
	// without the focus (views with HighlightInactive).
	InactiveViewSelectedLineBgColor []string `yaml:"inactiveViewSelectedLineBgColor,omitempty" json:"inactiveViewSelectedLineBgColor,omitempty" toml:"inactiveViewSelectedLineBgColor,omitempty"`
	// DefaultFgColor is the text of views.
	DefaultFgColor []string `yaml:"defaultFgColor,omitempty" json:"defaultFgColor,omitempty" toml:"defaultFgColor,omitempty"`
	// DangerColor marks a dangerous Dialog choice (Choice.Danger).
	DangerColor []string `yaml:"dangerColor,omitempty" json:"dangerColor,omitempty" toml:"dangerColor,omitempty"`
	// CommandColor shows a Dialog choice's Commands.
	CommandColor []string `yaml:"commandColor,omitempty" json:"commandColor,omitempty" toml:"commandColor,omitempty"`
}

// Theme is a parsed ThemeConfig. Apply sets it on the Gui, ApplyView on a
// view; give it to Stack.Theme for Dialog, Prompt and Popup. Apps render
// their own text with the styles' Render.
type Theme struct {
	ActiveBorder         Style
	InactiveBorder       Style
	Options              Style
	SelectedLine         Style
	InactiveSelectedLine Style
	DefaultText          Style
	Danger               Style
	Command              Style
}

// DefaultTheme returns the theme used when none is set. It follows
// lazygit's defaults, except that a selected line is in reverse video
// (as Dialog always showed it) rather than on blue.
func DefaultTheme() *Theme {
	return &Theme{
		ActiveBorder:         Style{Fg: gocui.ColorGreen, Attr: gocui.AttrBold},
		InactiveBorder:       Style{},
		Options:              Style{Fg: gocui.ColorBlue},
		SelectedLine:         Style{Attr: gocui.AttrReverse},
		InactiveSelectedLine: Style{Attr: gocui.AttrBold},
		DefaultText:          Style{},
		Danger:               Style{Fg: gocui.ColorRed},
		Command:              Style{Fg: gocui.ColorCyan},
	}
}

// Theme parses the config over its Preset, if any, and DefaultTheme. The
// error names every key that does not parse. Only built-in presets are
// known here; Config.ResolveTheme also knows the user's own themes.
func (c ThemeConfig) Theme() (*Theme, error) { return resolveTheme(c, nil) }

// resolveTheme parses top over the chain of themes its Preset names:
// custom themes (each may name another in its own Preset), ending at a
// built-in preset or at DefaultTheme.
func resolveTheme(top ThemeConfig, custom map[string]ThemeConfig) (*Theme, error) {
	type layer struct {
		prefix string // names the layer in errors
		c      ThemeConfig
	}
	layers := []layer{{"theme", top}}
	var chain []string
	for name := top.Preset; name != ""; {
		from := layers[len(layers)-1].prefix
		if c, ok := custom[name]; ok {
			if slices.Contains(chain, name) {
				return nil, fmt.Errorf("%s: preset: themes refer to each other: %s -> %s", from, strings.Join(chain, " -> "), name)
			}
			chain = append(chain, name)
			layers = append(layers, layer{"themes." + name, c})
			name = c.Preset
			continue
		}
		p, ok := ThemePreset(name)
		if !ok {
			known := append(ThemeNames(), slices.Sorted(maps.Keys(custom))...)
			return nil, fmt.Errorf("%s: preset: unknown theme %q (known: %s)", from, name, strings.Join(known, ", "))
		}
		layers = append(layers, layer{"theme " + name, p})
		break
	}
	t := DefaultTheme()
	var errs []error
	for _, l := range slices.Backward(layers) {
		errs = append(errs, l.c.parseInto(t, l.prefix)...)
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return t, nil
}

// parseInto sets on t every key that c sets, and returns an error,
// prefixed with prefix, for each key that does not parse.
func (c ThemeConfig) parseInto(t *Theme, prefix string) []error {
	var errs []error
	set := func(key string, names []string, bg bool, dst *Style) {
		if len(names) == 0 {
			return
		}
		s, err := parseStyle(names, bg)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %s: %w", prefix, key, err))
			return
		}
		*dst = s
	}
	set("activeBorderColor", c.ActiveBorderColor, false, &t.ActiveBorder)
	set("inactiveBorderColor", c.InactiveBorderColor, false, &t.InactiveBorder)
	set("optionsTextColor", c.OptionsTextColor, false, &t.Options)
	set("selectedLineBgColor", c.SelectedLineBgColor, true, &t.SelectedLine)
	set("inactiveViewSelectedLineBgColor", c.InactiveViewSelectedLineBgColor, true, &t.InactiveSelectedLine)
	set("defaultFgColor", c.DefaultFgColor, false, &t.DefaultText)
	set("dangerColor", c.DangerColor, false, &t.Danger)
	set("commandColor", c.CommandColor, false, &t.Command)
	return errs
}

// Merge returns c with every key that is set in over replaced by over's.
func (c ThemeConfig) Merge(over ThemeConfig) ThemeConfig {
	pick := func(dst *[]string, src []string) {
		if len(src) > 0 {
			*dst = slices.Clone(src)
		}
	}
	if over.Preset != "" {
		c.Preset = over.Preset
	}
	pick(&c.ActiveBorderColor, over.ActiveBorderColor)
	pick(&c.InactiveBorderColor, over.InactiveBorderColor)
	pick(&c.OptionsTextColor, over.OptionsTextColor)
	pick(&c.SelectedLineBgColor, over.SelectedLineBgColor)
	pick(&c.InactiveViewSelectedLineBgColor, over.InactiveViewSelectedLineBgColor)
	pick(&c.DefaultFgColor, over.DefaultFgColor)
	pick(&c.DangerColor, over.DangerColor)
	pick(&c.CommandColor, over.CommandColor)
	return c
}

// Apply sets the theme on g: frame and title colours, with the focused
// view's frame highlighted (g.Highlight), and the default text colour of
// views created from now on.
func (t *Theme) Apply(g *gocui.Gui) {
	g.Highlight = true
	g.SelFrameColor = t.ActiveBorder.FgAttr()
	g.SelFgColor = t.ActiveBorder.FgAttr()
	g.FrameColor = t.InactiveBorder.FgAttr()
	g.FgColor = t.InactiveBorder.FgAttr()
}

// ApplyView sets the theme's text and selected-line colours on v. Whether
// the selected line is shown stays the app's choice (v.Highlight,
// v.HighlightInactive).
func (t *Theme) ApplyView(v *gocui.View) {
	v.FgColor = t.DefaultText.FgAttr()
	v.SelBgColor = t.SelectedLine.BgAttr()
	v.InactiveViewSelBgColor = t.InactiveSelectedLine.BgAttr()
}

// Style is a foreground and background colour with text attributes. The
// zero Style leaves the terminal's defaults.
type Style struct {
	// Fg and Bg are gocui colours (gocui.ColorDefault for none).
	Fg, Bg gocui.Attribute
	// Attr holds gocui text attributes (gocui.AttrBold, ...).
	Attr gocui.Attribute
}

// ParseStyle parses colour and attribute names as ThemeConfig describes
// them; the colour is the foreground.
func ParseStyle(names []string) (Style, error) { return parseStyle(names, false) }

// ParseBgStyle is ParseStyle with the colour as the background.
func ParseBgStyle(names []string) (Style, error) { return parseStyle(names, true) }

var namedColors = map[string]gocui.Attribute{
	"default": gocui.ColorDefault,
	"black":   gocui.ColorBlack,
	"red":     gocui.ColorRed,
	"green":   gocui.ColorGreen,
	"yellow":  gocui.ColorYellow,
	"blue":    gocui.ColorBlue,
	"magenta": gocui.ColorMagenta,
	"cyan":    gocui.ColorCyan,
	"white":   gocui.ColorWhite,
}

var namedAttrs = map[string]gocui.Attribute{
	"bold":          gocui.AttrBold,
	"dim":           gocui.AttrDim,
	"italic":        gocui.AttrItalic,
	"underline":     gocui.AttrUnderline,
	"blink":         gocui.AttrBlink,
	"reverse":       gocui.AttrReverse,
	"strikethrough": gocui.AttrStrikeThrough,
}

func parseStyle(names []string, bg bool) (Style, error) {
	var s Style
	for _, raw := range names {
		name := strings.ToLower(strings.TrimSpace(raw))
		if a, ok := namedAttrs[name]; ok {
			s.Attr |= a
			continue
		}
		c, err := parseColor(name)
		if err != nil {
			return Style{}, fmt.Errorf("%q: %w", raw, err)
		}
		if bg {
			s.Bg = c
		} else {
			s.Fg = c
		}
	}
	return s, nil
}

func parseColor(name string) (gocui.Attribute, error) {
	if c, ok := namedColors[name]; ok {
		return c, nil
	}
	if hex, ok := strings.CutPrefix(name, "#"); ok {
		if len(hex) != 6 {
			return 0, errors.New("want #rrggbb")
		}
		v, err := strconv.ParseUint(hex, 16, 32)
		if err != nil {
			return 0, errors.New("want #rrggbb")
		}
		return gocui.NewRGBColor(int32(v>>16), int32(v>>8&0xff), int32(v&0xff)), nil
	}
	if n, err := strconv.Atoi(name); err == nil {
		if n < 0 || n > 255 {
			return 0, errors.New("colour index out of 0-255")
		}
		return gocui.Get256Color(int32(n)), nil
	}
	return 0, errors.New("unknown colour or attribute")
}

// FgAttr is the style as one gocui attribute for a foreground field
// (FgColor, FrameColor, ...).
func (s Style) FgAttr() gocui.Attribute { return s.Fg | s.Attr }

// BgAttr is the style as one gocui attribute for a background field
// (SelBgColor, ...).
func (s Style) BgAttr() gocui.Attribute { return s.Bg | s.Attr }

// Codes returns the SGR codes of the style, for Color.
func (s Style) Codes() []string {
	var codes []string
	for _, a := range []struct {
		attr gocui.Attribute
		code string
	}{
		{gocui.AttrBold, "1"}, {gocui.AttrDim, "2"}, {gocui.AttrItalic, "3"},
		{gocui.AttrUnderline, "4"}, {gocui.AttrBlink, "5"},
		{gocui.AttrReverse, "7"}, {gocui.AttrStrikeThrough, "9"},
	} {
		if s.Attr&a.attr != 0 {
			codes = append(codes, a.code)
		}
	}
	if c := colorCode(s.Fg, 30, "38"); c != "" {
		codes = append(codes, c)
	}
	if c := colorCode(s.Bg, 40, "48"); c != "" {
		codes = append(codes, c)
	}
	return codes
}

// colorCode is the SGR code of colour c: base+n for the 8 basic colours,
// ext;5;n for the 256-colour palette, ext;2;r;g;b for RGB.
func colorCode(c gocui.Attribute, base int, ext string) string {
	c &= gocui.AttrColorBits
	if c == gocui.ColorDefault || !c.IsValidColor() {
		return ""
	}
	if c&gocui.AttrIsRGBColor != 0 {
		r, g, b := c.RGB()
		return fmt.Sprintf("%s;2;%d;%d;%d", ext, r, g, b)
	}
	n := int(c &^ gocui.AttrIsValidColor)
	if n < 8 {
		return strconv.Itoa(base + n)
	}
	return ext + ";5;" + strconv.Itoa(n)
}

// Render wraps s in the style's SGR sequence, for view content.
func (s Style) Render(text string) string { return Color(text, s.Codes()...) }
