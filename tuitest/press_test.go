package tuitest

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/jesseduffield/gocui"

	"github.com/cristianradulescu/gocuikit"
)

// scenario is a small app whose bindings exercise every dispatch rule.
type scenario struct {
	g     *gocui.Gui
	km    gocuikit.Keymap
	stack *gocuikit.Stack
	log   []string
}

func newScenario(g *gocui.Gui) (*scenario, error) {
	s := &scenario{g: g, stack: gocuikit.NewStack(g)}
	s.km.Modal = s.stack.Active
	help := &gocuikit.Popup{Name: "help", Stack: s.stack}
	rec := func(m string) func() error { return func() error { s.log = append(s.log, m); return nil } }
	never := func() bool { return false }
	s.km.Add(
		gocuikit.Binding{Views: []string{"list"}, Keys: []any{gocui.KeyEnter}, When: never, Handler: rec("list enter")},
		gocuikit.Binding{Views: []string{"list"}, Keys: []any{'x'}, When: never, Handler: rec("x")},
		gocuikit.Binding{Views: []string{"list"}, Keys: []any{'?'}, Handler: func() error { s.log = append(s.log, "help"); return help.Open("text") }},
		gocuikit.Binding{Views: []string{"help"}, Keys: []any{gocui.KeyEsc}, Handler: func() error { s.log = append(s.log, "close"); return help.Close() }},
		gocuikit.Binding{Keys: []any{gocui.KeyEnter}, Handler: rec("global enter")},
		gocuikit.Binding{Keys: []any{'q'}, Handler: rec("q")},
		gocuikit.Binding{Keys: []any{'r'}, Handler: rec("r")},
		gocuikit.Binding{Keys: []any{gocui.KeyCtrlC}, InPopup: true, Handler: rec("ctrl+c")},
		gocuikit.Binding{Keys: []any{gocui.KeyTab}, Handler: func() error {
			s.log = append(s.log, "tab")
			next := "field"
			if v := g.CurrentView(); v != nil && v.Name() == "field" {
				next = "list"
			}
			_, err := g.SetCurrentView(next)
			return err
		}},
		gocuikit.Binding{Keys: []any{gocui.KeyCtrlQ}, InPopup: true, Handler: func() error { return gocui.ErrQuit }},
	)
	g.SetManagerFunc(func(g *gocui.Gui) error {
		if _, _, err := gocuikit.SetView(g, "list", gocuikit.Rect{X0: 0, Y0: 0, X1: 30, Y1: 10}); err != nil {
			return err
		}
		v, created, err := gocuikit.SetView(g, "field", gocuikit.Rect{X0: 31, Y0: 0, X1: 70, Y1: 2})
		if err != nil {
			return err
		}
		if created {
			v.Editable = true
			v.Editor = &gocuikit.FieldEditor{}
		}
		if g.CurrentView() == nil {
			if _, err := g.SetCurrentView("list"); err != nil {
				return err
			}
		}
		return s.stack.Layout(g)
	})
	return s, s.km.Apply(g)
}

func (s *scenario) field() string {
	v, err := s.g.View("field")
	if err != nil {
		return "<no field>"
	}
	return v.TextArea.GetContent()
}

var keys = []any{
	gocui.KeyEnter, // list declines: global
	'x',            // declined, no global: nothing, no error
	'q',            // global rune in a non-editable view
	gocui.KeyTab,   // to the field
	'q', 'z',       // typed: global runes never fire in an editable view
	gocui.KeyCtrlC, // global non-rune key from an editable view
	gocui.KeyEnter, // the field editor leaves Enter to the global binding
	gocui.KeyTab,   // back to the list
	'?',            // opens the popup
	'r',            // global, blocked behind the popup
	gocui.KeyCtrlC, // InPopup: still works
	gocui.KeyEsc,   // closes the popup
	'r',            // global again
}

// TestPressMatchesGocui runs the same keys through gocui's real event loop
// (headless, replayed events) and through Press, and requires the same
// result, so tests built on Press see what users get.
func TestPressMatchesGocui(t *testing.T) {
	g, err := gocui.NewGui(gocui.NewGuiOpts{OutputMode: gocui.OutputTrue, Headless: true, Width: 80, Height: 24, PlayRecording: true})
	if err != nil {
		t.Fatal(err)
	}
	real, err := newScenario(g)
	if err != nil {
		t.Fatal(err)
	}
	// MainLoop lays out only after handling an event; in a terminal the
	// first event is tcell's initial resize. Replayed keys have no such
	// event, so lay out once before the loop starts.
	if err := g.ForceLayoutAndRedraw(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- g.MainLoop() }()
	send := func(k any) {
		ev := &gocui.TcellKeyEventWrapper{Mod: tcell.ModNone}
		switch k := k.(type) {
		case rune:
			ev.Key, ev.Ch = tcell.KeyRune, k
		case gocui.Key:
			ev.Key = tcell.Key(k)
		}
		select {
		case g.ReplayedEvents.Keys <- ev:
		case <-time.After(5 * time.Second):
			t.Fatalf("event loop stopped taking keys at %v", k)
		}
	}
	for _, k := range keys {
		send(k)
	}
	send(gocui.KeyCtrlQ)
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, gocui.ErrQuit) {
			t.Fatalf("MainLoop: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("MainLoop did not end")
	}
	realLog, realField := strings.Join(real.log, ","), real.field()
	g.Close()

	g2 := New(t, 80, 24)
	sim, err := newScenario(g2)
	if err != nil {
		t.Fatal(err)
	}
	Draw(t, g2)
	for _, k := range keys {
		if err := Press(t, g2, &sim.km, k); err != nil {
			t.Fatalf("Press(%v): %v", k, err)
		}
	}
	simLog, simField := strings.Join(sim.log, ","), sim.field()

	want := "global enter,q,tab,ctrl+c,global enter,tab,help,ctrl+c,close,r"
	if realLog != want {
		t.Errorf("gocui ran   %s\nexpected    %s", realLog, want)
	}
	if simLog != realLog || simField != realField {
		t.Errorf("Press differs from gocui:\nPress: %s field %q\ngocui: %s field %q", simLog, simField, realLog, realField)
	}
	if realField != "qz" {
		t.Errorf("field = %q, want qz", realField)
	}
}
