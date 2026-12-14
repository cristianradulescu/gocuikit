// Package gocuikit holds UI building blocks for terminal applications built
// on gocui (the lazygit fork, github.com/jesseduffield/gocui):
//
//   - Keymap: one table of Bindings drives the gocui keybindings, the status
//     bar hints and the generated help. Bindings can apply conditionally
//     (When), falling through to global keys, and global keys are blocked
//     while a popup is open (Modal).
//   - Stack: popups in opening order with focus and cursor handling.
//     Dialog, Prompt and Popup are components on it; Custom wraps an app's
//     own popup.
//   - List and ListState: a filterable list that keeps its selection by key,
//     and its scroll position.
//   - FieldEditor (single-line input), MinSize (terminal too small),
//     Background (work off the UI goroutine), Copy (clipboard).
//   - Text helpers that understand SGR styling and measure wide characters:
//     Truncate, Fit, PadRight, JoinStatus, WrapHanging, WrapStyled,
//     IndentWrap, Chunk.
//   - Theme: colours read from a config file in lazygit's gui.theme format
//     (ThemeConfig), applied to frames, views and the Stack's popups;
//     built-in presets (ThemeNames) such as catppuccin-mocha and tokyonight.
//   - Config files: LoadConfig reads an app's YAML config file into its own
//     struct, which embeds Config for the theme and the user's named
//     themes (LoadThemes, ResolveTheme); ConfigDir locates it.
//   - View helpers: Rect, Centered, SetView, DeleteView, IsUnknownView.
//
// Untrusted text is made safe in the termsafe subpackage, which does not
// depend on gocui; headless test helpers, including Press, which dispatches
// keys exactly as gocui does, are in tuitest.
package gocuikit
