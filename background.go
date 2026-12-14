package gocuikit

import "github.com/jesseduffield/gocui"

// Background runs work away from the UI goroutine, then runs the function
// work returns on the UI goroutine, where it may touch app state and views.
// Apps keep one in a field so tests can swap in tuitest.Inline.
type Background func(work func() func() error)

// NewBackground runs work on a new goroutine and applies its result through
// g.Update; an error from the result ends MainLoop unless g.ErrorHandler
// swallows it.
func NewBackground(g *gocui.Gui) Background {
	return func(work func() func() error) {
		go func() {
			apply := work()
			if apply != nil {
				g.Update(func(*gocui.Gui) error { return apply() })
			}
		}()
	}
}
