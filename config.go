package gocuikit

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Config is the part of an app's YAML config file that gocuikit reads.
// Embed it inline in the app's own config struct, next to the app's keys:
//
//	type config struct {
//		gocuikit.Config `yaml:",inline"`
//		Refresh int     `yaml:"refresh"`
//	}
//
// and read the file with LoadConfig.
type Config struct {
	// Theme is the theme in use: a built-in preset or one of Themes,
	// and keys that override it.
	Theme ThemeConfig `yaml:"theme,omitempty"`
	// Themes are the user's own named themes. theme.preset selects one,
	// and one may start from another theme through its own preset.
	// LoadThemes adds the themes kept in files.
	Themes map[string]ThemeConfig `yaml:"themes,omitempty"`
}

// ResolveTheme parses Theme over the theme its preset names, looked up in
// Themes and then in the built-in presets. The error names every key that
// does not parse, with the theme it is in, and themes whose name is taken
// by a built-in preset.
func (c Config) ResolveTheme() (*Theme, error) {
	for _, name := range ThemeNames() {
		if _, ok := c.Themes[name]; ok {
			return nil, fmt.Errorf("themes.%s: name of a built-in theme; pick another name and use preset: %s to start from it", name, name)
		}
	}
	return resolveTheme(c.Theme, c.Themes)
}

// LoadThemes adds to Themes the themes kept in files in dir: each
// name.yml (or name.yaml) holds the keys of one ThemeConfig, at the top
// level, and is named after its file. A missing dir is no error. The error
// names a file that does not parse, and a theme defined twice.
func (c *Config) LoadThemes(dir string) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	from := map[string]string{} // theme name -> file
	for _, e := range entries {
		ext := filepath.Ext(e.Name())
		if e.IsDir() || (ext != ".yml" && ext != ".yaml") {
			continue
		}
		name := strings.TrimSuffix(e.Name(), ext)
		path := filepath.Join(dir, e.Name())
		if prev, ok := from[name]; ok {
			return fmt.Errorf("%s: theme %q is also in %s", path, name, prev)
		}
		if _, ok := c.Themes[name]; ok {
			return fmt.Errorf("%s: theme %q is also in the config's themes", path, name)
		}
		var tc ThemeConfig
		if err := LoadConfig(path, &tc); err != nil {
			return err
		}
		if c.Themes == nil {
			c.Themes = map[string]ThemeConfig{}
		}
		c.Themes[name] = tc
		from[name] = path
	}
	return nil
}

// ConfigDir returns the directory of app's configuration:
// $XDG_CONFIG_HOME/app, or ~/.config/app, on Linux (os.UserConfigDir
// for other systems). It does not create it.
func ConfigDir(app string) (string, error) {
	if app == "" || app == "." || app == ".." || strings.ContainsAny(app, `/\`) {
		return "", fmt.Errorf("config dir: bad app name %q", app)
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, app), nil
}

// LoadConfig decodes the YAML file at path into dst, usually a pointer to
// the app's config struct, filled with the defaults beforehand: keys the
// file leaves out keep them. A missing or empty file is no error and
// leaves dst as it is. A key that dst has no field for is an error, so
// typos do not go unnoticed; errors name the file and line.
func LoadConfig(path string, dst any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(dst); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
