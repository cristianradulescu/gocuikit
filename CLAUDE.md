# CLAUDE.md

gocuikit: UI building blocks for terminal applications built on gocui
(lazygit's fork, `github.com/jesseduffield/gocui`): keymap with generated
hints and help, popup stack with dialogs/prompts/popups, filterable lists,
SGR-aware text helpers, untrusted-text sanitizing and headless test helpers.
See README.md for the user-facing overview.

## Commands

```sh
make check   # gofmt check + go vet + staticcheck + go test -race ./...
make cover   # coverage summary
```

Run `make check` after every change.

## Repository

- Remote: `origin`, github.com/cristianradulescu/gocuikit (public, served
  by proxy.golang.org). Push only when asked.
- Module `github.com/cristianradulescu/gocuikit`, not tagged yet: the apps
  pin a pseudo-version of `main`. Once tagged, the exported API follows
  semver: a breaking change needs a major version or a very good reason
  before v1.

## Layout

- `gocuikit` (root):
  - `keymap.go`: `Binding`/`Keymap`. `Registrations` is the one place that
    decides the gocui registration order (globals first); `Apply` and
    `tuitest.Press` both use it.
  - `stack.go`: `Stack`, `Component`, `Custom`. `dialog.go`, `prompt.go`,
    `popup.go`: the components; they hold their `*Stack` and never set
    focus themselves.
  - `list.go`: `ListState` (selection + scroll) and `List[T]` (items,
    filter, selection kept by key).
  - `text.go`, `wrap.go`: text helpers; `editor.go`: `FieldEditor`;
    `minsize.go`; `background.go`; `layout.go`; `clipboard.go`.
  - `theme.go`, `theme_presets.go`: `ThemeConfig` (lazygit's gui.theme
    keys) and `Theme`; `config.go`: `LoadConfig` (YAML), `Config` with the
    user's named themes, `ConfigDir`.
- `examples/config`: example config file and theme file;
  `TestExampleConfig` loads them, so keep them valid.
  - `example_test.go`: runnable examples shown in the package docs; keep
    them in step with the README.
- `termsafe`: makes untrusted text safe to print. Standard library only, so
  packages that must not import gocui can use it.
- `tuitest`: headless test helpers. `press_test.go` replays keys through
  gocui's real `MainLoop` (`PlayRecording`) and requires `Press` to give
  the same result: change `Press` only together with that test.

## Rules

- Generic only: no feature that serves a single kind of application
  belongs here. Application-specific pieces stay in the application.
- Dependencies: gocui (pinned to a master pseudo-version; never
  `go get @latest`, which resolves to the 2016 v0.3.0 tag), uniseg and
  go.yaml.in/yaml/v3 (config files);
  tcell (already required by gocui) only in tests, for replayed key
  events. Ask before adding any other. Tests use plain `testing`.
- Text helpers measure width with uniseg, never `len` or rune counts, and
  understand SGR sequences.
- Text that comes from outside the program goes through `termsafe` before
  any view; library components never write raw external text themselves.
- gocui keeps the screen in a package global: tests that create a Gui must
  not call `t.Parallel()`.
- gocui facts: `SetView` returns the view **and** a wrapped
  `ErrUnknownView` on first creation (no `errors.Is`; use
  `IsUnknownView`). Dispatch order is view binding, then the editor for
  editable views, then global bindings; rune bindings never fire in editable
  views. A handler returning `ErrKeybindingNotHandled` falls back only to a
  global binding registered *before* it, and that error reaches MainLoop
  (which exits) unless `Gui.ErrorHandler` swallows it; `Keymap.Apply` does
  both. `MainLoop` lays out only after handling an event, and handles every
  queued key before laying out: popups must lay out when they open
  (`Stack.Open` does).
