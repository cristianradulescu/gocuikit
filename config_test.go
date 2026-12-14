package gocuikit

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/jesseduffield/gocui"
)

func writeFile(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

type appConfig struct {
	Config  `yaml:",inline"`
	Refresh int `yaml:"refresh"`
}

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")
	writeFile(t, path, `
refresh: 5
theme:
  preset: mine
  optionsTextColor: [yellow]
themes:
  mine:
    preset: nord
    activeBorderColor: [red, bold]
`)
	cfg := appConfig{Refresh: 1}
	if err := LoadConfig(path, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Refresh != 5 || cfg.Theme.Preset != "mine" || cfg.Themes["mine"].Preset != "nord" {
		t.Fatalf("decoded %+v", cfg)
	}
	th, err := cfg.ResolveTheme()
	if err != nil {
		t.Fatal(err)
	}
	nord, _ := ThemeConfig{Preset: "nord"}.Theme()
	if th.ActiveBorder != (Style{Fg: gocui.ColorRed, Attr: gocui.AttrBold}) {
		t.Errorf("custom theme key lost: %+v", th.ActiveBorder)
	}
	if th.Options != (Style{Fg: gocui.ColorYellow}) {
		t.Errorf("override lost: %+v", th.Options)
	}
	if th.SelectedLine != nord.SelectedLine {
		t.Errorf("built-in base lost: %+v", th.SelectedLine)
	}
}

func TestLoadConfigMissingAndEmpty(t *testing.T) {
	dir := t.TempDir()
	cfg := appConfig{Refresh: 3}
	if err := LoadConfig(filepath.Join(dir, "nope.yml"), &cfg); err != nil {
		t.Fatalf("missing file: %v", err)
	}
	empty := filepath.Join(dir, "empty.yml")
	writeFile(t, empty, "# nothing yet\n")
	if err := LoadConfig(empty, &cfg); err != nil {
		t.Fatalf("empty file: %v", err)
	}
	if cfg.Refresh != 3 {
		t.Errorf("defaults lost: %+v", cfg)
	}
}

func TestLoadConfigErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yml")
	writeFile(t, path, "theme:\n  activeBordrColor: [red]\n")
	var cfg appConfig
	err := LoadConfig(path, &cfg)
	if err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "line 2") ||
		!strings.Contains(err.Error(), "activeBordrColor") {
		t.Errorf("unknown key: %v", err)
	}
}

func TestLoadThemes(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.yml"), "preset: b\nactiveBorderColor: [red]\n")
	writeFile(t, filepath.Join(dir, "b.yaml"), "optionsTextColor: [\"208\"]\n")
	writeFile(t, filepath.Join(dir, "notes.txt"), "not a theme")
	cfg := Config{Theme: ThemeConfig{Preset: "a"}}
	if err := cfg.LoadThemes(dir); err != nil {
		t.Fatal(err)
	}
	th, err := cfg.ResolveTheme()
	if err != nil {
		t.Fatal(err)
	}
	if th.ActiveBorder.Fg != gocui.ColorRed || th.Options.Fg != gocui.Get256Color(208) {
		t.Errorf("chain a -> b: %+v", th)
	}

	if err := (&Config{}).LoadThemes(filepath.Join(dir, "missing")); err != nil {
		t.Errorf("missing dir: %v", err)
	}
	dup := Config{Themes: map[string]ThemeConfig{"a": {}}}
	if err := dup.LoadThemes(dir); err == nil || !strings.Contains(err.Error(), "a.yml") {
		t.Errorf("theme in both config and file: %v", err)
	}
	writeFile(t, filepath.Join(dir, "b.yml"), "")
	if err := (&Config{}).LoadThemes(dir); err == nil || !strings.Contains(err.Error(), `"b"`) {
		t.Errorf("b.yml and b.yaml: %v", err)
	}
}

func TestResolveThemeErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		cfg  Config
		want []string
	}{
		{
			name: "bad key in custom theme",
			cfg: Config{
				Theme:  ThemeConfig{Preset: "mine", DangerColor: []string{"nope"}},
				Themes: map[string]ThemeConfig{"mine": {ActiveBorderColor: []string{"#12"}}},
			},
			want: []string{"themes.mine: activeBorderColor", "theme: dangerColor"},
		},
		{
			name: "unknown preset",
			cfg: Config{
				Theme:  ThemeConfig{Preset: "mine"},
				Themes: map[string]ThemeConfig{"mine": {Preset: "nope"}},
			},
			want: []string{"themes.mine: preset: unknown theme \"nope\"", "nord", "mine"},
		},
		{
			name: "cycle",
			cfg: Config{
				Theme:  ThemeConfig{Preset: "a"},
				Themes: map[string]ThemeConfig{"a": {Preset: "b"}, "b": {Preset: "a"}},
			},
			want: []string{"a -> b -> a"},
		},
		{
			name: "built-in name",
			cfg:  Config{Themes: map[string]ThemeConfig{"nord": {}}},
			want: []string{"themes.nord", "built-in"},
		},
	} {
		_, err := tc.cfg.ResolveTheme()
		for _, w := range tc.want {
			if err == nil || !strings.Contains(err.Error(), w) {
				t.Errorf("%s: want %q in %v", tc.name, w, err)
			}
		}
	}
}

func TestConfigDir(t *testing.T) {
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" {
		t.Skip("os.UserConfigDir ignores XDG_CONFIG_HOME here")
	}
	t.Setenv("XDG_CONFIG_HOME", "/xdg")
	if d, err := ConfigDir("myapp"); err != nil || d != "/xdg/myapp" {
		t.Errorf("ConfigDir = %q, %v", d, err)
	}
	for _, bad := range []string{"", ".", "..", "a/b"} {
		if _, err := ConfigDir(bad); err == nil {
			t.Errorf("ConfigDir(%q) should fail", bad)
		}
	}
}

// The example config in examples/config must load, and each of its themes
// must resolve.
func TestExampleConfig(t *testing.T) {
	dir := filepath.Join("examples", "config")
	var cfg Config
	if err := LoadConfig(filepath.Join(dir, "config.yml"), &cfg); err != nil {
		t.Fatal(err)
	}
	if err := cfg.LoadThemes(filepath.Join(dir, "themes")); err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.ResolveTheme(); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Themes) < 3 {
		t.Fatalf("themes: %v", cfg.Themes)
	}
	for name := range cfg.Themes {
		c := cfg
		c.Theme = ThemeConfig{Preset: name}
		if _, err := c.ResolveTheme(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
