package gocuikit

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/jesseduffield/gocui"
)

func TestParseStyle(t *testing.T) {
	tests := []struct {
		names []string
		bg    bool
		want  Style
		codes string
	}{
		{nil, false, Style{}, ""},
		{[]string{"green", "bold"}, false, Style{Fg: gocui.ColorGreen, Attr: gocui.AttrBold}, "1;32"},
		{[]string{"Blue"}, true, Style{Bg: gocui.ColorBlue}, "44"},
		{[]string{"default"}, false, Style{}, ""},
		{[]string{"reverse", "underline"}, true, Style{Attr: gocui.AttrReverse | gocui.AttrUnderline}, "4;7"},
		{[]string{"208"}, false, Style{Fg: gocui.Get256Color(208)}, "38;5;208"},
		{[]string{"#ff8000", "italic"}, true, Style{Bg: gocui.NewRGBColor(255, 128, 0), Attr: gocui.AttrItalic}, "3;48;2;255;128;0"},
	}
	for _, tt := range tests {
		parse := ParseStyle
		if tt.bg {
			parse = ParseBgStyle
		}
		got, err := parse(tt.names)
		if err != nil {
			t.Errorf("%q: %v", tt.names, err)
			continue
		}
		if got != tt.want {
			t.Errorf("%q = %+v, want %+v", tt.names, got, tt.want)
		}
		if c := strings.Join(got.Codes(), ";"); c != tt.codes {
			t.Errorf("%q codes = %q, want %q", tt.names, c, tt.codes)
		}
	}
	for _, bad := range []string{"grene", "#fff", "#gggggg", "256", "-1"} {
		if _, err := ParseStyle([]string{bad}); err == nil {
			t.Errorf("%q: no error", bad)
		}
	}
}

func TestStyleRender(t *testing.T) {
	s := Style{Fg: gocui.ColorRed, Attr: gocui.AttrBold}
	if got := s.Render("x"); got != "\x1b[1;31mx\x1b[0m" {
		t.Errorf("Render = %q", got)
	}
	if got := (Style{}).Render("x"); got != "x" {
		t.Errorf("zero Render = %q", got)
	}
}

func TestThemeConfig(t *testing.T) {
	var c ThemeConfig
	err := json.Unmarshal([]byte(`{"activeBorderColor": ["cyan", "bold"], "selectedLineBgColor": ["blue"]}`), &c)
	if err != nil {
		t.Fatal(err)
	}
	th, err := c.Theme()
	if err != nil {
		t.Fatal(err)
	}
	if th.ActiveBorder != (Style{Fg: gocui.ColorCyan, Attr: gocui.AttrBold}) {
		t.Errorf("ActiveBorder = %+v", th.ActiveBorder)
	}
	if th.SelectedLine != (Style{Bg: gocui.ColorBlue}) {
		t.Errorf("SelectedLine = %+v (a BgColor key sets the background)", th.SelectedLine)
	}
	if th.Danger != DefaultTheme().Danger {
		t.Errorf("unset key should keep the default: %+v", th.Danger)
	}

	_, err = ThemeConfig{ActiveBorderColor: []string{"grene"}, CommandColor: []string{"#12"}}.Theme()
	if err == nil || !strings.Contains(err.Error(), "activeBorderColor") || !strings.Contains(err.Error(), "commandColor") {
		t.Errorf("error should name both bad keys: %v", err)
	}
}

func TestThemeApply(t *testing.T) {
	g := headless(t)
	th := DefaultTheme()
	th.Apply(g)
	if !g.Highlight || g.SelFrameColor != gocui.ColorGreen|gocui.AttrBold {
		t.Errorf("Highlight %v, SelFrameColor %v", g.Highlight, g.SelFrameColor)
	}
	th.SelectedLine = Style{Bg: gocui.ColorBlue}
	s := NewStack(g)
	s.Theme = th
	p := &Popup{Name: "p", Stack: s, Configure: func(v *gocui.View) {
		if v.SelBgColor != gocui.ColorBlue {
			t.Errorf("Configure ran before the theme: SelBgColor %v", v.SelBgColor)
		}
	}}
	if err := p.Open("text"); err != nil {
		t.Fatal(err)
	}
	v, err := g.View("p")
	if err != nil {
		t.Fatal(err)
	}
	if v.SelBgColor != gocui.ColorBlue || v.InactiveViewSelBgColor != gocui.AttrBold {
		t.Errorf("view colours: sel %v, inactive %v", v.SelBgColor, v.InactiveViewSelBgColor)
	}
}

func TestDialogUsesTheme(t *testing.T) {
	s := NewStack(headless(t))
	s.Theme = DefaultTheme()
	s.Theme.SelectedLine = Style{Bg: gocui.ColorBlue}
	s.Theme.Danger = Style{Fg: gocui.ColorMagenta}
	d := &Dialog{Name: "d", Stack: s}
	if err := d.Open("", nil, []Choice{{Label: "a"}, {Label: "b", Danger: true}}, 0); err != nil {
		t.Fatal(err)
	}
	lines := d.Lines(20)
	if !strings.HasPrefix(lines[0], "\x1b[44m") || !strings.HasPrefix(lines[1], "\x1b[35m") {
		t.Errorf("lines = %q", lines)
	}
}

func TestThemePresets(t *testing.T) {
	names := ThemeNames()
	for _, want := range []string{"catppuccin-mocha", "catppuccin-latte", "tokyonight", "tokyonight-day"} {
		if !slices.Contains(names, want) {
			t.Errorf("ThemeNames lacks %q: %q", want, names)
		}
	}
	for _, name := range names {
		th, err := ThemeConfig{Preset: name}.Theme()
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if th.SelectedLine.Bg == gocui.ColorDefault || th.DefaultText.Fg == gocui.ColorDefault {
			t.Errorf("%s: selected line or text colour unset: %+v", name, th)
		}
	}
}

func TestThemePresetOverride(t *testing.T) {
	th, err := ThemeConfig{Preset: "catppuccin-mocha", ActiveBorderColor: []string{"red"}}.Theme()
	if err != nil {
		t.Fatal(err)
	}
	if th.ActiveBorder != (Style{Fg: gocui.ColorRed}) {
		t.Errorf("override lost: %+v", th.ActiveBorder)
	}
	if th.SelectedLine.Bg != gocui.NewRGBColor(0x31, 0x32, 0x44) {
		t.Errorf("preset key lost: %+v", th.SelectedLine)
	}

	// ThemePreset hands out copies.
	p, _ := ThemePreset("catppuccin-mocha")
	p.ActiveBorderColor[0] = "red"
	if q, _ := ThemePreset("catppuccin-mocha"); q.ActiveBorderColor[0] == "red" {
		t.Error("ThemePreset shares its slices")
	}

	_, err = ThemeConfig{Preset: "nope"}.Theme()
	if err == nil || !strings.Contains(err.Error(), "catppuccin-mocha") {
		t.Errorf("unknown preset error should list the known ones: %v", err)
	}
}
