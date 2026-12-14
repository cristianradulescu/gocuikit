# gocuikit

UI building blocks for terminal applications built on
[gocui](https://github.com/jesseduffield/gocui) (the fork maintained by
lazygit).

gocui gives you views, keybindings and an event loop. gocuikit adds the
pieces most lazygit-style tools end up writing themselves:

- **Keymap**: one table of bindings drives the gocui keybindings, the
  status bar hints and a generated help screen, so they cannot drift apart.
  Bindings can apply conditionally and fall through to global keys; global
  keys are blocked while a popup is open.
- **Stack**: popups in opening order, with focus and cursor handling.
  Closing a popup returns the focus to where it was. `Dialog` (message box
  or choice list), `Prompt` (single-line input with live `OnChange`) and
  `Popup` (scrollable text) are ready-made components; `Custom` wraps your
  own.
- **List / ListState**: a filterable list that keeps its selection on the
  same item when items are reloaded or the filter changes, and scrolls
  minimally.
- **Text helpers** that measure in terminal cells (wide characters,
  grapheme clusters) and understand SGR styling: `Truncate`,
  `TruncateMiddle`, `Fit`, `PadRight`, `JoinStatus`, `WrapHanging`,
  `WrapStyled`, `IndentWrap`, `Chunk`, `Color`, `Bold`, `Dim`.
- **Theme**: colours in lazygit's `gui.theme` format (`activeBorderColor:
  [green, bold]`, `selectedLineBgColor: [blue]`, `"#rrggbb"`, ...), read
  from the app's own config file into `ThemeConfig` and applied to the
  frames, the app's views and the popups. Built-in presets: Catppuccin,
  Tokyo Night, Dracula, Gruvbox, Nord. See [Theming](#theming).
- **Config files**: `LoadConfig` reads the app's YAML config file
  (`~/.config/<app>/config.yml`) into the app's own struct, which embeds
  `Config` for the theme and the user's own named themes. See
  [Config files](#config-files).
- **Odds and ends**: `FieldEditor` (single-line input), `MinSize` (terminal
  too small notice), `Background` (work off the UI goroutine), `Copy`
  (clipboard through wl-copy/xclip/xsel or OSC 52), and view helpers
  `Rect`, `Centered`, `SetView`, `DeleteView`, `IsUnknownView`.

Two subpackages:

- **termsafe** makes untrusted text (process names, file names, command
  output) safe to print: control characters, escape sequences and bidi
  overrides become visible escapes. It uses only the standard library.
- **tuitest** runs a gocui app headlessly in tests: draw the screen as
  text, type into editable views, and `Press` keys with exactly the
  dispatch rules of gocui's event loop.

## Install

```sh
go get github.com/cristianradulescu/gocuikit
```

There is no release tag yet, so this pins a pseudo-version of `main`.

Requires Go 1.26. gocui has no recent release tag, so gocuikit pins a
commit of its master branch; your application should require the same
gocui version (Go's minimal version selection will pick it for you).

## Example

```go
g, err := gocui.NewGui(gocui.NewGuiOpts{OutputMode: gocui.OutputTrue})
if err != nil {
	return err
}
defer g.Close()

stack := gocuikit.NewStack(g)
help := &gocuikit.Popup{Name: "help", Title: "Help", Stack: stack}
km := &gocuikit.Keymap{Modal: stack.Active}
km.Add(
	gocuikit.Binding{
		Keys: []any{'q'}, Handler: func() error { return gocui.ErrQuit },
		Label: "q", Description: "quit", Hint: "q quit",
	},
	gocuikit.Binding{
		Keys: []any{'?'}, Handler: func() error { return help.Open(km.Help("", "main")) },
		Label: "?", Description: "show this help", Hint: "? help",
	},
)
km.Add(help.Bindings('q', gocui.KeyEsc)...)

g.SetManagerFunc(func(g *gocui.Gui) error {
	maxX, maxY := g.Size()
	v, created, err := gocuikit.SetView(g, "main", gocuikit.Rect{X0: 0, Y0: 0, X1: maxX - 1, Y1: maxY - 2})
	if err != nil {
		return err
	}
	if created {
		if _, err := g.SetCurrentView("main"); err != nil {
			return err
		}
	}
	v.Subtitle = strings.Join(km.Hints("main"), "  ")
	return stack.Layout(g) // last, so popups stay on top
})
if err := km.Apply(g); err != nil {
	return err
}
if err := g.MainLoop(); err != nil && err != gocui.ErrQuit {
	return err
}
```

More runnable examples are in [example_test.go](example_test.go) and in
the package documentation (`go doc -all github.com/cristianradulescu/gocuikit`).

## Theming

`ThemeConfig` holds the colours as a config file has them, with yaml,
json and toml tags. Read it with [`LoadConfig`](#config-files), or embed
it in your config struct and decode with the library you already use:

```yaml
theme:
  activeBorderColor: [green, bold]
  inactiveBorderColor: [default]
  optionsTextColor: [blue]
  selectedLineBgColor: [blue]
  inactiveViewSelectedLineBgColor: [bold]
  defaultFgColor: [default]
  dangerColor: [red]       # Dialog choices with Danger
  commandColor: [cyan]     # Dialog choice Commands
```

Colours: `default`, `black`, `red`, `green`, `yellow`, `blue`, `magenta`,
`cyan`, `white`, a 256-colour index (`"208"`) or `"#rrggbb"`. Attributes:
`bold`, `dim`, `italic`, `underline`, `blink`, `reverse`,
`strikethrough`. Keys ending in `BgColor` set the background. A key left
out keeps its default (`DefaultTheme`: lazygit's, except a reverse-video
selected line).

```go
theme, err := cfg.Theme.Theme() // the error names every bad key
if err != nil {
	return err
}
theme.Apply(g)       // frame and title colours, focused frame highlighted
stack.Theme = theme  // Dialog, Prompt, Popup
// in the layout, when a view is created:
theme.ApplyView(v)   // text and selected-line colours
// and for text you write into a view (titles and subtitles take no SGR):
fmt.Fprint(status, theme.Options.Render(strings.Join(km.Hints("main"), "  ")))
```

### Built-in themes

`preset` starts from a built-in theme; the other keys override it:

```yaml
theme:
  preset: catppuccin-mocha
  activeBorderColor: ["#f9e2af", bold]   # optional overrides
```

| Preset | Variants |
|---|---|
| Catppuccin | `catppuccin-latte`, `catppuccin-frappe`, `catppuccin-macchiato`, `catppuccin-mocha` |
| Tokyo Night | `tokyonight` (night), `tokyonight-storm`, `tokyonight-moon`, `tokyonight-day` |
| Others | `dracula`, `gruvbox-dark`, `nord` |

The presets use `#rrggbb` colours, so the Gui needs
`OutputMode: gocui.OutputTrue` and a terminal with 24-bit colour; they
set no background, so pair a light preset (`catppuccin-latte`,
`tokyonight-day`) with a light terminal profile. `ThemeNames` lists the
presets (e.g. for a settings screen) and `ThemePreset` returns one as a
`ThemeConfig` to copy from.

For colour keys of your own, put them next to the `ThemeConfig` and parse
them with `ParseStyle` (foreground) or `ParseBgStyle`.

## Config files

`LoadConfig` reads a YAML file into the app's config struct. Embed
`Config` inline for the `theme` and `themes` keys, and set the defaults
before loading: keys the file leaves out keep them. A missing or empty
file is no error; a key the struct has no field for is, so typos show
up, and errors name the file and line.

```go
type config struct {
	gocuikit.Config `yaml:",inline"`
	Refresh         int `yaml:"refresh"`
}

dir, err := gocuikit.ConfigDir("myapp") // $XDG_CONFIG_HOME/myapp or ~/.config/myapp
if err != nil {
	return err
}
cfg := config{Refresh: 2}
if err := gocuikit.LoadConfig(filepath.Join(dir, "config.yml"), &cfg); err != nil {
	return err
}
if err := cfg.LoadThemes(filepath.Join(dir, "themes")); err != nil {
	return err
}
theme, err := cfg.ResolveTheme()
```

Users define their own themes under `themes`, or one per file in
`themes/<name>.yml` (the `ThemeConfig` keys at the top level), and select
one with `theme.preset` like a built-in. A theme can start from another
(built-in or custom) through its own `preset`:

```yaml
# ~/.config/myapp/config.yml
theme:
  preset: mine
  optionsTextColor: [yellow]   # still overrides the selected theme
themes:
  mine:
    preset: nord
    activeBorderColor: ["#ebcb8b", bold]
```

[examples/config](examples/config) is a commented config file with
every theme key, and a theme in a file of its own; copy it to
`~/.config/<app>/` to start from it.

`ResolveTheme` reports, together, every key that does not parse (as
`themes.mine: activeBorderColor: ...`), an unknown preset, themes that
refer to each other in a loop, and a custom theme named like a built-in
one (pick another name and start from it with `preset`).

## Testing your application

```go
func TestHelp(t *testing.T) {
	g := tuitest.New(t, 80, 24) // headless; do not use t.Parallel
	app := newApp(g)            // sets the manager and applies the keymap
	tuitest.Draw(t, g)
	if err := tuitest.Press(t, g, app.keymap, '?'); err != nil {
		t.Fatal(err)
	}
	tuitest.AssertContains(t, "help", tuitest.Buffer(t, g, "help"), "show this help")
}
```

Use `tuitest.Inline(t)` as the app's `Background` so asynchronous work
finishes before the next assertion.

## Notes on gocui

A few gocui behaviours that gocuikit handles for you and that are worth
knowing when you write your own views:

- `SetView` returns `ErrUnknownView` (wrapped, so `errors.Is` does not see
  it) when it creates a view; use `gocuikit.SetView` or `IsUnknownView`.
- A key goes to the focused view's binding, then to the editor of an
  editable view, then to global bindings. Rune bindings never fire in
  editable views.
- A handler returning `ErrKeybindingNotHandled` falls back only to a global
  binding registered before it, and the error would end `MainLoop`;
  `Keymap.Apply` registers globals first and swallows that error.
- `MainLoop` handles every queued key before laying out again, so a popup
  must lay out as soon as it opens; `Stack.Open` does.

## Development

```sh
make check   # gofmt, go vet, staticcheck, go test -race
make cover   # coverage summary
make help    # all targets
```

## License

[MIT](LICENSE)
