package gocuikit

import (
	"slices"

	"github.com/jesseduffield/gocui"
)

// Component is a popup that a Stack shows: it creates or updates its own
// view on every Layout. Dialog, Prompt and Popup are components; Custom
// wraps an app's own drawing function.
type Component interface {
	View() string
	Layout(g *gocui.Gui) error
}

// Stack keeps the open popups in opening order. The newest has the focus;
// closing it focuses the one below, and closing the last one returns the
// focus to the view that had it before the first opened. Opening lays out
// at once: gocui handles every queued key before the next layout, so keys
// typed right after the one that opened a popup must already reach it.
//
// The app's layout manager calls Layout last, so popups stay on top.
type Stack struct {
	// Refocus, if set, focuses view once the last popup has closed, in
	// place of g.SetCurrentView; apps use it to keep their own focus state.
	// view is "" if nothing was focused when the first popup opened.
	Refocus func(view string) error
	// Theme styles Dialog, Prompt and Popup; nil means DefaultTheme.
	// Set it before the first popup opens: views take it when created.
	Theme *Theme

	g      *gocui.Gui
	open   []Component
	before string
}

// NewStack returns an empty stack for g.
func NewStack(g *gocui.Gui) *Stack { return &Stack{g: g} }

// theme returns Theme, or DefaultTheme when it (or s) is nil.
func (s *Stack) theme() *Theme {
	if s == nil || s.Theme == nil {
		return DefaultTheme()
	}
	return s.Theme
}

// Active reports whether any popup is open (for Keymap.Modal).
func (s *Stack) Active() bool { return len(s.open) > 0 }

// Has reports whether the popup with the given view is open.
func (s *Stack) Has(view string) bool { return s.index(view) >= 0 }

// Top returns the view of the newest popup, "" when none is open.
func (s *Stack) Top() string {
	if len(s.open) == 0 {
		return ""
	}
	return s.open[len(s.open)-1].View()
}

// Before returns the view that had the focus before the first popup opened.
func (s *Stack) Before() string { return s.before }

func (s *Stack) index(view string) int {
	return slices.IndexFunc(s.open, func(c Component) bool { return c.View() == view })
}

// Open shows c on top of the open popups and focuses it. Opening a popup
// that is already open moves it to the top.
func (s *Stack) Open(c Component) error {
	if len(s.open) == 0 {
		s.before = ""
		if v := s.g.CurrentView(); v != nil {
			s.before = v.Name()
		}
	}
	if i := s.index(c.View()); i >= 0 {
		s.open = slices.Delete(s.open, i, i+1)
	}
	s.open = append(s.open, c)
	if err := s.Layout(s.g); err != nil {
		return err
	}
	return s.focus(c.View())
}

// Close closes the popup with the given view, if open. When it was the
// newest, the focus moves to the one below it (or back to where it was
// before the first popup opened).
func (s *Stack) Close(view string) error {
	i := s.index(view)
	if i < 0 {
		return nil
	}
	wasTop := i == len(s.open)-1
	s.open = slices.Delete(s.open, i, i+1)
	if err := DeleteView(s.g, view); err != nil {
		return err
	}
	if !wasTop {
		return nil
	}
	if top := s.Top(); top != "" {
		return s.focus(top)
	}
	if s.Refocus != nil {
		if err := s.Refocus(s.before); err != nil {
			return err
		}
	} else if s.before != "" {
		if _, err := s.g.SetCurrentView(s.before); err != nil && !IsUnknownView(err) {
			return err // an unknown view: the layout manager picks the focus
		}
	}
	s.syncCursor()
	return nil
}

// CloseTop closes the newest popup.
func (s *Stack) CloseTop() error { return s.Close(s.Top()) }

// CloseAll closes every popup, newest first.
func (s *Stack) CloseAll() error {
	for s.Active() {
		if err := s.CloseTop(); err != nil {
			return err
		}
	}
	return nil
}

// Layout draws the open popups in opening order, each above the previous.
func (s *Stack) Layout(g *gocui.Gui) error {
	for _, c := range s.open {
		if err := c.Layout(g); err != nil {
			return err
		}
		if _, err := g.SetViewOnTop(c.View()); err != nil && !IsUnknownView(err) {
			return err
		}
	}
	return nil
}

func (s *Stack) focus(view string) error {
	if _, err := s.g.SetCurrentView(view); err != nil {
		return err
	}
	s.syncCursor()
	return nil
}

// syncCursor shows the cursor exactly when the focused view takes text.
func (s *Stack) syncCursor() {
	v := s.g.CurrentView()
	s.g.Cursor = v != nil && v.Editable
}

// Custom is a Component drawn by an app function, for popups specific to
// one app. Draw creates or updates the view named Name.
type Custom struct {
	Name string
	Draw func(g *gocui.Gui) error
}

// View returns the popup's view name.
func (c *Custom) View() string { return c.Name }

// Layout calls Draw.
func (c *Custom) Layout(g *gocui.Gui) error { return c.Draw(g) }
