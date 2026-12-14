package gocuikit

import (
	"github.com/jesseduffield/gocui"
)

// Prompt is a single-line text input in a framed box, shown on Stack.
// OnChange fires on every edit, which allows live filtering.
type Prompt struct {
	Name     string
	Title    string
	Stack    *Stack
	OnChange func(text string)
	OnSubmit func(text string) error
	OnCancel func() error
	// Place returns where the prompt goes on a maxX×maxY screen (a frame
	// of height 2 holds one line). nil centers a box 60 cells wide.
	Place func(maxX, maxY int) Rect
	// Configure, if set, styles the view when it is created, after the
	// Stack's theme (e.g.
	// v.Frame = false for a prompt inside a status bar).
	Configure func(v *gocui.View)

	text string
}

// View returns the prompt's view name.
func (p *Prompt) View() string { return p.Name }

// Active reports whether the prompt is shown.
func (p *Prompt) Active() bool { return p.Stack.Has(p.Name) }

// Text returns the current input.
func (p *Prompt) Text() string { return p.text }

// Open shows the prompt pre-filled with text and focuses it.
func (p *Prompt) Open(text string) error {
	if p.Active() {
		if err := p.Close(); err != nil { // start over with the new text
			return err
		}
	}
	p.text = text
	return p.Stack.Open(p)
}

// Close hides the prompt.
func (p *Prompt) Close() error { return p.Stack.Close(p.Name) }

// Layout creates or positions the prompt view when active.
func (p *Prompt) Layout(g *gocui.Gui) error {
	if !p.Active() {
		return nil
	}
	maxX, maxY := g.Size()
	r := Centered(maxX, maxY, min(60, maxX-4), 2)
	if p.Place != nil {
		r = p.Place(maxX, maxY)
	}
	v, created, err := SetView(g, p.Name, r)
	if err != nil {
		return err
	}
	if created {
		v.Title = p.Title
		v.Editable = true
		p.Stack.theme().ApplyView(v)
		v.Editor = &FieldEditor{OnChange: func(v *gocui.View) {
			p.text = v.TextArea.GetContent()
			if p.OnChange != nil {
				p.OnChange(p.text)
			}
		}}
		if p.Configure != nil {
			p.Configure(v)
		}
		v.TextArea.TypeString(p.text)
		v.RenderTextArea()
	}
	return nil
}

// Bindings returns the Enter and Esc bindings of the prompt view.
func (p *Prompt) Bindings() []Binding {
	return []Binding{
		{Views: []string{p.Name}, Keys: []any{gocui.KeyEnter}, Handler: func() error {
			if p.OnSubmit != nil {
				return p.OnSubmit(p.text)
			}
			return nil
		}},
		{Views: []string{p.Name}, Keys: []any{gocui.KeyEsc}, Handler: func() error {
			if p.OnCancel != nil {
				return p.OnCancel()
			}
			return nil
		}},
	}
}
