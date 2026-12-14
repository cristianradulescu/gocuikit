package gocuikit

import "github.com/jesseduffield/gocui"

// FieldEditor edits a single-line input field. Keys that move between
// fields or confirm (Enter, Tab, Shift+Tab, Esc, ↑, ↓) are left to the
// keybindings; everything else goes to gocui's default editor.
type FieldEditor struct {
	// Accept, if set, filters typed runes (Space arrives as ' '): a rune it
	// rejects is swallowed, e.g. spaces in a domain name.
	Accept func(r rune) bool
	// OnChange, if set, runs after each edit that changed the text.
	OnChange func(v *gocui.View)
}

// Edit implements gocui.Editor.
func (e *FieldEditor) Edit(v *gocui.View, key gocui.Key, ch rune, mod gocui.Modifier) bool {
	switch key {
	case gocui.KeyEnter, gocui.KeyTab, gocui.KeyBacktab, gocui.KeyEsc, gocui.KeyArrowUp, gocui.KeyArrowDown:
		return false
	}
	if e.Accept != nil {
		r := ch
		if key == gocui.KeySpace {
			r = ' '
		}
		if r != 0 && !e.Accept(r) {
			return true
		}
	}
	before := v.TextArea.GetContent()
	handled := gocui.DefaultEditor.Edit(v, key, ch, mod)
	if e.OnChange != nil && v.TextArea.GetContent() != before {
		e.OnChange(v)
	}
	return handled
}
