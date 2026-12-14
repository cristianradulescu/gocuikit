package gocuikit_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jesseduffield/gocui"

	"github.com/cristianradulescu/gocuikit"
	"github.com/cristianradulescu/gocuikit/tuitest"
)

// app is a minimal app: a list view, an editable field and a popup stack.
type app struct {
	g     *gocui.Gui
	km    gocuikit.Keymap
	stack *gocuikit.Stack
	log   []string
}

func newApp(t *testing.T) *app {
	t.Helper()
	a := &app{g: tuitest.New(t, 80, 24)}
	a.stack = gocuikit.NewStack(a.g)
	a.km.Modal = a.stack.Active
	a.g.SetManagerFunc(func(g *gocui.Gui) error {
		for _, r := range []struct {
			name     string
			rect     gocuikit.Rect
			editable bool
		}{{"list", gocuikit.Rect{X0: 0, Y0: 0, X1: 39, Y1: 20}, false}, {"field", gocuikit.Rect{X0: 40, Y0: 0, X1: 79, Y1: 2}, true}} {
			v, created, err := gocuikit.SetView(g, r.name, r.rect)
			if err != nil {
				return err
			}
			if created {
				v.Editable = r.editable
				if r.editable {
					v.Editor = &gocuikit.FieldEditor{}
				}
			}
		}
		if g.CurrentView() == nil {
			if _, err := g.SetCurrentView("list"); err != nil {
				return err
			}
		}
		return a.stack.Layout(g)
	})
	tuitest.Draw(t, a.g)
	return a
}

func (a *app) rec(s string) func() error {
	return func() error { a.log = append(a.log, s); return nil }
}

func (a *app) apply(t *testing.T) {
	t.Helper()
	if err := a.km.Apply(a.g); err != nil {
		t.Fatal(err)
	}
}

func (a *app) focus(t *testing.T, view string) {
	t.Helper()
	if _, err := a.g.SetCurrentView(view); err != nil {
		t.Fatal(err)
	}
}

func (a *app) current() string {
	if v := a.g.CurrentView(); v != nil {
		return v.Name()
	}
	return ""
}

func TestKeymapFallbackToGlobal(t *testing.T) {
	a := newApp(t)
	enabled := false
	// The view binding is added first; Apply still registers the global
	// one before it, or gocui would never fall back to it.
	a.km.Add(
		gocuikit.Binding{Views: []string{"list"}, Keys: []any{gocui.KeyEnter}, When: func() bool { return enabled }, Handler: a.rec("view")},
		gocuikit.Binding{Keys: []any{gocui.KeyEnter}, Handler: a.rec("global")},
		gocuikit.Binding{Views: []string{"list"}, Keys: []any{'u'}, When: func() bool { return false }, Handler: a.rec("u")},
	)
	a.apply(t)

	if err := tuitest.Press(t, a.g, &a.km, gocui.KeyEnter); err != nil {
		t.Fatal(err)
	}
	enabled = true
	if err := tuitest.Press(t, a.g, &a.km, gocui.KeyEnter); err != nil {
		t.Fatal(err)
	}
	// A declined key with no global binding is not an error: MainLoop
	// would otherwise exit.
	if err := tuitest.Press(t, a.g, &a.km, 'u'); err != nil {
		t.Fatalf("declined key: %v", err)
	}
	if got := strings.Join(a.log, ","); got != "global,view" {
		t.Errorf("ran %s, want global,view", got)
	}
}

func TestKeymapApplyKeepsErrorHandler(t *testing.T) {
	a := newApp(t)
	other := errors.New("boom")
	a.g.ErrorHandler = func(err error) error { return errors.Join(err, errors.New("seen")) }
	a.km.Add(gocuikit.Binding{Keys: []any{'x'}, Handler: func() error { return other }})
	a.apply(t)
	err := tuitest.Press(t, a.g, &a.km, 'x')
	if !errors.Is(err, other) || !strings.Contains(err.Error(), "seen") {
		t.Errorf("err = %v, want boom through the previous handler", err)
	}
}

func TestKeymapEditableViewGetsRunes(t *testing.T) {
	a := newApp(t)
	a.km.Add(
		gocuikit.Binding{Keys: []any{'q'}, Handler: a.rec("quit")},
		gocuikit.Binding{Views: []string{"field"}, Keys: []any{'z'}, Handler: a.rec("field z")},
		gocuikit.Binding{Keys: []any{gocui.KeyCtrlC}, Handler: a.rec("ctrl+c")},
	)
	a.apply(t)
	a.focus(t, "field")
	for _, k := range []any{'q', 'z', gocui.KeyCtrlC} {
		if err := tuitest.Press(t, a.g, &a.km, k); err != nil {
			t.Fatal(err)
		}
	}
	if got := strings.Join(a.log, ","); got != "ctrl+c" {
		t.Errorf("ran %s, want only ctrl+c", got)
	}
	if got := tuitest.Buffer(t, a.g, "field"); strings.TrimSpace(got) != "qz" {
		t.Errorf("field = %q, want the typed runes", got)
	}
}

func TestKeymapModalBlocksGlobals(t *testing.T) {
	a := newApp(t)
	a.km.Add(
		gocuikit.Binding{Keys: []any{'r'}, Handler: a.rec("refresh"), Hint: "r refresh"},
		gocuikit.Binding{Keys: []any{gocui.KeyCtrlC}, InPopup: true, Handler: a.rec("quit"), Hint: "^c quit"},
	)
	p := &gocuikit.Popup{Name: "help", Stack: a.stack}
	a.km.Add(p.Bindings(gocui.KeyEsc)...)
	a.apply(t)
	if err := p.Open("some help"); err != nil {
		t.Fatal(err)
	}
	for _, k := range []any{'r', gocui.KeyCtrlC} {
		if err := tuitest.Press(t, a.g, &a.km, k); err != nil {
			t.Fatal(err)
		}
	}
	if got := strings.Join(a.log, ","); got != "quit" {
		t.Errorf("ran %s, want only quit behind the popup", got)
	}
	if got := a.km.Hints("help"); !slices.Equal(got, []string{"^c quit"}) {
		t.Errorf("hints in popup = %q", got)
	}
	if err := tuitest.Press(t, a.g, &a.km, gocui.KeyEsc); err != nil {
		t.Fatal(err)
	}
	if a.stack.Active() || a.current() != "list" {
		t.Errorf("after Esc: active=%v focus=%q", a.stack.Active(), a.current())
	}
	if got := a.km.Hints("list"); !slices.Equal(got, []string{"r refresh", "^c quit"}) {
		t.Errorf("hints = %q", got)
	}
}

func TestKeymapHintsFollowState(t *testing.T) {
	var km gocuikit.Keymap
	on, applies := false, true
	km.Add(
		gocuikit.Binding{Keys: []any{'q'}, Hint: "q quit", Handler: func() error { return nil }},
		gocuikit.Binding{Views: []string{"list", "other"}, Keys: []any{'b'}, Handler: func() error { return nil },
			HintFunc: func() string {
				if on {
					return "b unblacklist"
				}
				return "b blacklist"
			}, When: func() bool { return applies }, Label: "b", Description: "toggle", Section: "List"},
	)
	if got := km.Hints("list"); !slices.Equal(got, []string{"b blacklist", "q quit"}) {
		t.Errorf("hints = %q", got)
	}
	on = true
	if got := km.Hints("other"); !slices.Equal(got, []string{"b unblacklist", "q quit"}) {
		t.Errorf("hints = %q", got)
	}
	applies = false
	if got := km.Hints("list"); !slices.Equal(got, []string{"q quit"}) {
		t.Errorf("hints when not applicable = %q", got)
	}
	secs := km.Sections("list", "other")
	if len(secs) != 1 || len(secs[0].Bindings) != 1 {
		t.Errorf("a binding on two views must be listed once: %+v", secs)
	}
}

func TestStackFocusAndCursor(t *testing.T) {
	a := newApp(t)
	var refocused []string
	a.stack.Refocus = func(view string) error {
		refocused = append(refocused, view)
		_, err := a.g.SetCurrentView(view)
		return err
	}
	box := &gocuikit.Custom{Name: "box", Draw: func(g *gocui.Gui) error {
		_, _, err := gocuikit.SetView(g, "box", gocuikit.Rect{X0: 5, Y0: 5, X1: 30, Y1: 10})
		return err
	}}
	var changes []string
	pr := &gocuikit.Prompt{Name: "prompt", Stack: a.stack, OnChange: func(s string) { changes = append(changes, s) }}

	if err := a.stack.Open(box); err != nil {
		t.Fatal(err)
	}
	if err := pr.Open("ab"); err != nil {
		t.Fatal(err)
	}
	if a.current() != "prompt" || !a.g.Cursor || a.stack.Top() != "prompt" {
		t.Fatalf("focus=%q cursor=%v top=%q", a.current(), a.g.Cursor, a.stack.Top())
	}
	tuitest.TypeInto(t, a.g, "prompt", "c")
	if pr.Text() != "abc" || !slices.Equal(changes, []string{"abc"}) {
		t.Errorf("text=%q changes=%q", pr.Text(), changes)
	}
	if err := pr.Close(); err != nil {
		t.Fatal(err)
	}
	if a.current() != "box" || a.g.Cursor {
		t.Errorf("after closing the prompt: focus=%q cursor=%v", a.current(), a.g.Cursor)
	}
	if err := a.stack.CloseTop(); err != nil {
		t.Fatal(err)
	}
	if a.current() != "list" || !slices.Equal(refocused, []string{"list"}) {
		t.Errorf("focus=%q refocused=%q", a.current(), refocused)
	}
	if _, err := a.g.View("box"); err == nil {
		t.Error("closed popup's view still exists")
	}
}

func TestStackCloseBelowKeepsFocus(t *testing.T) {
	a := newApp(t)
	p1 := &gocuikit.Popup{Name: "p1", Stack: a.stack}
	p2 := &gocuikit.Popup{Name: "p2", Stack: a.stack}
	if err := p1.Open("one"); err != nil {
		t.Fatal(err)
	}
	if err := p2.Open("two"); err != nil {
		t.Fatal(err)
	}
	if err := p1.Close(); err != nil {
		t.Fatal(err)
	}
	if a.current() != "p2" || p1.Active() || !p2.Active() {
		t.Errorf("focus=%q p1=%v p2=%v", a.current(), p1.Active(), p2.Active())
	}
	// Reopening an open popup brings it to the top.
	if err := p1.Open("one again"); err != nil {
		t.Fatal(err)
	}
	if err := p2.Open("two again"); err != nil {
		t.Fatal(err)
	}
	if a.stack.Top() != "p2" {
		t.Errorf("top = %q", a.stack.Top())
	}
	if err := a.stack.CloseAll(); err != nil {
		t.Fatal(err)
	}
	if a.stack.Active() || a.current() != "list" {
		t.Errorf("after CloseAll: active=%v focus=%q", a.stack.Active(), a.current())
	}
}

// A choice whose handler opens the dialog again must leave it focused at
// once, so that the next key reaches it without waiting for a layout.
func TestDialogReopenedByChoice(t *testing.T) {
	a := newApp(t)
	d := &gocuikit.Dialog{Name: "dialog", Stack: a.stack}
	a.km.Add(d.Bindings()...)
	a.km.Add(gocuikit.Binding{Keys: []any{'j'}, Handler: a.rec("list j")})
	a.apply(t)
	var second func() error
	first := func() error {
		return d.Open(" Second ", []string{"again"}, []gocuikit.Choice{{Label: "x"}, {Label: "y", Handler: second}}, 0)
	}
	second = a.rec("y")
	if err := d.Open(" First ", nil, []gocuikit.Choice{{Label: "go", Handler: first}}, 0); err != nil {
		t.Fatal(err)
	}
	for _, k := range []any{gocui.KeyEnter, 'j', gocui.KeyEnter} {
		if err := tuitest.Press(t, a.g, &a.km, k); err != nil {
			t.Fatal(err)
		}
	}
	if got := strings.Join(a.log, ","); got != "y" {
		t.Errorf("ran %q, want y", got)
	}
	if d.Active() || a.current() != "list" {
		t.Errorf("active=%v focus=%q", d.Active(), a.current())
	}
}

func TestPromptKeys(t *testing.T) {
	a := newApp(t)
	var submitted string
	moved := 0
	pr := &gocuikit.Prompt{Name: "filter", Stack: a.stack,
		OnSubmit: func(s string) error { submitted = s; return nil },
		OnCancel: func() error { submitted = "cancelled"; return nil },
	}
	a.km.Add(pr.Bindings()...)
	a.km.Add(gocuikit.Binding{Views: []string{"filter"}, Keys: []any{gocui.KeyArrowDown}, Handler: func() error { moved++; return nil }})
	a.apply(t)
	if err := pr.Open("ne"); err != nil {
		t.Fatal(err)
	}
	tuitest.TypeInto(t, a.g, "filter", "t")
	for _, k := range []any{gocui.KeyArrowDown, gocui.KeyEnter} {
		if err := tuitest.Press(t, a.g, &a.km, k); err != nil {
			t.Fatal(err)
		}
	}
	if submitted != "net" || moved != 1 {
		t.Errorf("submitted=%q moved=%d", submitted, moved)
	}
	if err := tuitest.Press(t, a.g, &a.km, gocui.KeyEsc); err != nil {
		t.Fatal(err)
	}
	if submitted != "cancelled" {
		t.Errorf("Esc: %q", submitted)
	}
}

func TestFieldEditorAccept(t *testing.T) {
	a := newApp(t)
	v, err := a.g.View("field")
	if err != nil {
		t.Fatal(err)
	}
	changes := 0
	v.Editor = &gocuikit.FieldEditor{
		Accept:   func(r rune) bool { return r != ' ' },
		OnChange: func(*gocui.View) { changes++ },
	}
	tuitest.TypeInto(t, a.g, "field", "a b")
	if got := v.TextArea.GetContent(); got != "ab" || changes != 2 {
		t.Errorf("content=%q changes=%d", got, changes)
	}
	if v.Editor.Edit(v, gocui.KeyTab, 0, gocui.ModNone) {
		t.Error("Tab must be left to the keybindings")
	}
}

func TestMinSize(t *testing.T) {
	g := tuitest.New(t, 40, 10)
	small := false
	g.SetManagerFunc(func(g *gocui.Gui) error {
		var err error
		small, err = gocuikit.MinSize{W: 60, H: 20, Note: "Ctrl+C quits."}.Layout(g)
		return err
	})
	screen := tuitest.Draw(t, g)
	if !small {
		t.Fatal("40×10 is smaller than 60×20")
	}
	tuitest.AssertContains(t, "screen", screen, "Terminal too small: 40×10.", "at least 60×20.", "Ctrl+C quits.")
}

func TestMinSizeBigEnough(t *testing.T) {
	small := true
	g2 := tuitest.New(t, 80, 24)
	g2.SetManagerFunc(func(g *gocui.Gui) error {
		var err error
		small, err = gocuikit.MinSize{W: 60, H: 20}.Layout(g)
		return err
	})
	tuitest.Draw(t, g2)
	if small {
		t.Error("80×24 is big enough")
	}
}

func TestInlineBackground(t *testing.T) {
	var bg gocuikit.Background = tuitest.Inline(t)
	got := ""
	bg(func() func() error {
		v := "loaded"
		return func() error { got = v; return nil }
	})
	if got != "loaded" {
		t.Errorf("got %q", got)
	}
}
