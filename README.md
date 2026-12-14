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
