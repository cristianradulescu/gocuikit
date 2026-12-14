package tuitest

import (
	"testing"

	"github.com/jesseduffield/gocui"
)

func TestHeadlessViewTypeAndAssert(t *testing.T) {
	g := New(t, 40, 10)
	g.SetManagerFunc(func(g *gocui.Gui) error {
		v, err := g.SetView("input", 0, 0, 30, 2, 0)
		if err != nil && v == nil {
			return err
		}
		if err != nil { // created
			v.Title = "Query"
			v.Editable = true
			v.Editor = gocui.DefaultEditor
			if _, err := g.SetCurrentView("input"); err != nil {
				return err
			}
		}
		return nil
	})
	Draw(t, g)
	TypeInto(t, g, "input", "example com")
	screen := Draw(t, g)

	AssertContains(t, "screen", screen, "Query", "example com")
	AssertNotContains(t, "screen", screen, "missing text")
	if got := Buffer(t, g, "input"); Flat(got) != "example com" {
		t.Errorf("Buffer = %q", got)
	}
}

func TestFlat(t *testing.T) {
	if got := Flat("  a\n  b\tc  "); got != "a b c" {
		t.Errorf("Flat = %q", got)
	}
}
