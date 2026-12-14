// Package tuitest holds helpers for testing gocui applications headlessly:
// a Gui without a terminal, its screen as text, view contents without
// styling, typing into editable views, and assertions that survive word
// wrapping.
//
// gocui keeps the screen in a package global, so tests that use these
// helpers must not call t.Parallel.
package tuitest

import (
	"strings"
	"testing"

	"github.com/jesseduffield/gocui"

	"github.com/cristianradulescu/gocuikit"
)

// New returns a headless Gui of w×h cells with 24-bit colour, closed when
// the test ends.
func New(t testing.TB, w, h int) *gocui.Gui {
	t.Helper()
	g, err := gocui.NewGui(gocui.NewGuiOpts{OutputMode: gocui.OutputTrue, Headless: true, Width: w, Height: h})
	if err != nil {
		t.Fatalf("creating headless gui: %v", err)
	}
	t.Cleanup(g.Close)
	return g
}

// Draw runs the layout manager and redraws, as the main loop does after
// each event, and returns the screen as text.
func Draw(t testing.TB, g *gocui.Gui) string {
	t.Helper()
	if err := g.ForceLayoutAndRedraw(); err != nil {
		t.Fatalf("layout: %v", err)
	}
	return g.Snapshot()
}

// Buffer returns the text of the named view without SGR styling.
func Buffer(t testing.TB, g *gocui.Gui, view string) string {
	t.Helper()
	v, err := g.View(view)
	if err != nil {
		t.Fatalf("view %q: %v", view, err)
	}
	return gocuikit.StripANSI(v.Buffer())
}

// TypeInto sends text to the editor of the named editable view, one key
// per rune, as gocui does for typed keys. Spaces are sent as KeySpace.
func TypeInto(t testing.TB, g *gocui.Gui, view, text string) {
	t.Helper()
	v, err := g.View(view)
	if err != nil {
		t.Fatalf("view %q: %v", view, err)
	}
	if !v.Editable || v.Editor == nil {
		t.Fatalf("view %q is not editable", view)
	}
	for _, r := range text {
		if r == ' ' {
			v.Editor.Edit(v, gocui.KeySpace, 0, gocui.ModNone)
			continue
		}
		v.Editor.Edit(v, 0, r, gocui.ModNone)
	}
}

// Flat collapses all whitespace to single spaces, so that assertions do not
// depend on where text wrapped.
func Flat(s string) string { return strings.Join(strings.Fields(s), " ") }

// AssertContains reports every want that text does not contain, comparing
// with whitespace collapsed (see Flat). what names the text in failures.
func AssertContains(t testing.TB, what, text string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(Flat(text), Flat(w)) {
			t.Errorf("%s: missing %q in:\n%s", what, w, text)
		}
	}
}

// AssertNotContains reports every unwanted string that text contains.
func AssertNotContains(t testing.TB, what, text string, unwanted ...string) {
	t.Helper()
	for _, u := range unwanted {
		if strings.Contains(Flat(text), Flat(u)) {
			t.Errorf("%s: unexpected %q in:\n%s", what, u, text)
		}
	}
}
