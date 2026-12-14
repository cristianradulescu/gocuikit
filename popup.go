package gocuikit

import (
	"strings"

	"github.com/jesseduffield/gocui"
)

// Popup is a framed, scrollable, read-only text box centered on screen,
// used for help and messages. It is shown on Stack.
type Popup struct {
	Name  string
	Title string
	Stack *Stack
	// Configure, if set, styles the view when it is created, after the
	// Stack's theme.
	Configure func(v *gocui.View)

	text   string
	origin int
}

// View returns the popup's view name.
func (p *Popup) View() string { return p.Name }

// Active reports whether the popup is shown.
func (p *Popup) Active() bool { return p.Stack.Has(p.Name) }

// Open shows text in the popup, on top of the stack.
func (p *Popup) Open(text string) error {
	p.text, p.origin = text, 0
	return p.Stack.Open(p)
}

// Close hides the popup.
func (p *Popup) Close() error { return p.Stack.Close(p.Name) }

// Scroll moves the popup content by delta lines.
func (p *Popup) Scroll(delta int) { p.origin = max(0, p.origin+delta) }

// Layout draws the popup when active.
func (p *Popup) Layout(g *gocui.Gui) error {
	if !p.Active() {
		return nil
	}
	maxX, maxY := g.Size()
	lines := strings.Split(strings.TrimRight(p.text, "\n"), "\n")
	w := 0
	for _, l := range lines {
		w = max(w, StringWidth(l))
	}
	r := Centered(maxX, maxY, w+3, len(lines)+1)
	v, created, err := SetView(g, p.Name, r)
	if err != nil {
		return err
	}
	if created {
		v.Wrap = false
		p.Stack.theme().ApplyView(v)
		if p.Configure != nil {
			p.Configure(v)
		}
	}
	v.Title = p.Title
	_, h := v.InnerSize()
	p.origin = min(p.origin, max(0, len(lines)-h))
	v.Clear()
	v.WriteString(strings.Join(lines[p.origin:], "\n"))
	return nil
}

// Bindings returns the close and scroll bindings of the popup view.
// closeKeys close it.
func (p *Popup) Bindings(closeKeys ...any) []Binding {
	return []Binding{
		{Views: []string{p.Name}, Keys: closeKeys, Handler: p.Close},
		{Views: []string{p.Name}, Keys: []any{'j', gocui.KeyArrowDown}, Handler: func() error { p.Scroll(1); return nil }},
		{Views: []string{p.Name}, Keys: []any{'k', gocui.KeyArrowUp}, Handler: func() error { p.Scroll(-1); return nil }},
	}
}
