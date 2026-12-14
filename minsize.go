package gocuikit

import (
	"fmt"

	"github.com/jesseduffield/gocui"
)

// MinSize covers the screen with a notice while the terminal is smaller
// than W×H cells. The app's other views keep their state underneath and
// come back on resize.
type MinSize struct {
	W, H int
	// Note is an extra line below the notice, e.g. "Ctrl+C quits."
	Note string
}

const viewTooSmall = "gocuikit.toosmall"

// Layout shows or removes the notice. When small is true the app should
// skip the rest of its layout.
func (m MinSize) Layout(g *gocui.Gui) (small bool, err error) {
	w, h := g.Size()
	if w >= m.W && h >= m.H {
		return false, DeleteView(g, viewTooSmall)
	}
	v, _, err := SetView(g, viewTooSmall, Rect{0, 0, max(w-1, 1), max(h-1, 1)})
	if err != nil {
		return true, err
	}
	v.Wrap = true
	text := fmt.Sprintf("Terminal too small: %d×%d.\nResize to at least %d×%d.", w, h, m.W, m.H)
	if m.Note != "" {
		text += "\n\n" + m.Note
	}
	v.SetContent(text)
	if _, err := g.SetViewOnTop(viewTooSmall); err != nil {
		return true, err
	}
	return true, nil
}
