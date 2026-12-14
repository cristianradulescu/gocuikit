package tuitest

import (
	"errors"
	"testing"

	"github.com/jesseduffield/gocui"

	"github.com/cristianradulescu/gocuikit"
)

// Press dispatches key (a gocui.Key or a rune, without modifiers) to the
// focused view the way gocui's event loop does with the bindings Apply
// installed, then lays out and redraws:
//
//   - the first binding of the focused view for the key runs; rune
//     bindings never match an editable view;
//   - if it returns gocui.ErrKeybindingNotHandled, the first global
//     binding registered before it may take the key;
//   - an editable view's editor gets the key before global bindings;
//   - a global binding takes a rune only in a non-editable view (and never
//     Ctrl+U/A/E in an editable one);
//   - a remaining error goes through g.ErrorHandler.
//
// The result is what the event loop would see: a non-nil error other than
// gocui.ErrQuit would end MainLoop.
func Press(t testing.TB, g *gocui.Gui, km *gocuikit.Keymap, key any) error {
	t.Helper()
	k, ch := split(t, key)
	v := g.CurrentView()
	var (
		err    error
		global *gocuikit.Registration
		done   bool
	)
	regs := km.Registrations()
	for i := range regs {
		r := &regs[i]
		if r.Key != key || r.Mod != gocui.ModNone {
			continue
		}
		if v != nil && r.View == v.Name() && (!v.Editable || ch == 0) {
			err = r.Handler(g, v)
			done = !errors.Is(err, gocui.ErrKeybindingNotHandled)
			break
		}
		if global == nil && r.View == "" && ((v != nil && !v.Editable) ||
			(ch == 0 && k != gocui.KeyCtrlU && k != gocui.KeyCtrlA && k != gocui.KeyCtrlE)) {
			global = r
		}
	}
	if !done {
		if v != nil && v.Editable && v.Editor != nil && v.Editor.Edit(v, k, ch, gocui.ModNone) {
			err, done = nil, true
		}
	}
	if !done && global != nil {
		err = global.Handler(g, v)
	}
	if err != nil && !errors.Is(err, gocui.ErrQuit) && g.ErrorHandler != nil {
		err = g.ErrorHandler(err)
	}
	if lerr := g.ForceLayoutAndRedraw(); lerr != nil {
		t.Fatalf("layout after %v: %v", key, lerr)
	}
	return err
}

func split(t testing.TB, key any) (gocui.Key, rune) {
	t.Helper()
	switch k := key.(type) {
	case gocui.Key:
		return k, 0
	case rune:
		return 0, k
	}
	t.Fatalf("key %v (%T) is neither a gocui.Key nor a rune", key, key)
	return 0, 0
}

// Inline is a gocuikit.Background for tests: it runs the work and its
// result at once, on the calling goroutine, and fails the test if the
// result returns an error.
func Inline(t testing.TB) gocuikit.Background {
	return func(work func() func() error) {
		if apply := work(); apply != nil {
			if err := apply(); err != nil {
				t.Errorf("background result: %v", err)
			}
		}
	}
}
