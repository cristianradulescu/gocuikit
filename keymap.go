package gocuikit

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/gocui"
)

// Binding is one keybinding. Keys are gocui.Key values or runes; any of them
// runs Handler when one of Views is focused. A binding with no Views is
// global: gocui runs it when the focused view has no binding for the key.
type Binding struct {
	Views   []string
	Keys    []any
	Mod     gocui.Modifier
	Handler func() error

	// When, if set, says whether the binding applies right now. When it
	// returns false the key falls through to a global binding for it (or
	// does nothing), and the hint is not shown.
	When func() bool
	// InPopup lets a global binding work while Keymap.Modal reports true
	// (a popup is open), e.g. Ctrl+C.
	InPopup bool

	// Label is how the keys are shown in help, e.g. "j/↓".
	Label string
	// Description is a short help text. Bindings without one are not listed.
	Description string
	// Section groups bindings in the help screen.
	Section string
	// Hint is shown in the status bar (e.g. "/ filter") while one of Views
	// is focused, or always for a global binding. One binding of a group can
	// carry the hint for all of them; a binding without Keys is a hint only.
	Hint string
	// HintFunc, if set, replaces Hint with text that depends on state
	// ("f follow" or "f unfollow"); "" hides it.
	HintFunc func() string
}

// Global reports whether the binding applies in every view.
func (b *Binding) Global() bool { return len(b.Views) == 0 }

func (b *Binding) applies() bool { return b.When == nil || b.When() }

func (b *Binding) hint() string {
	if b.HintFunc != nil {
		return b.HintFunc()
	}
	return b.Hint
}

func (b *Binding) on(view string) bool { return slices.Contains(b.Views, view) }

// Keymap is a registry of bindings. It is the single source of truth for
// the gocui keybindings, the status bar hints and the generated help, so
// they cannot drift apart.
type Keymap struct {
	// Modal, if set, reports whether a popup is open (e.g. Stack.Active).
	// While it does, global bindings without InPopup do nothing and their
	// hints are hidden, so keys meant for the screen below cannot act
	// behind a dialog.
	Modal func() bool

	bindings []*Binding
}

// Add registers bindings.
func (k *Keymap) Add(bs ...Binding) {
	for i := range bs {
		b := bs[i]
		k.bindings = append(k.bindings, &b)
	}
}

// Bindings returns copies of the registered bindings in registration order.
func (k *Keymap) Bindings() []Binding {
	out := make([]Binding, len(k.bindings))
	for i, b := range k.bindings {
		out[i] = *b
	}
	return out
}

func (k *Keymap) modal() bool { return k.Modal != nil && k.Modal() }

// Registration is one gocui keybinding as Apply installs it: one key on one
// view ("" for global).
type Registration struct {
	View    string
	Key     any
	Mod     gocui.Modifier
	Handler func(*gocui.Gui, *gocui.View) error
}

// Registrations returns the keybindings Apply installs, in the order it
// installs them: every global binding first, then the view bindings. When a
// view binding declines a key, gocui only falls back to a global binding
// registered before it, so globals must come first. tuitest.Press replays
// this list the way gocui does.
func (k *Keymap) Registrations() []Registration {
	var out []Registration
	for _, global := range []bool{true, false} {
		for _, b := range k.bindings {
			if b.Handler == nil || b.Global() != global {
				continue
			}
			h := k.wrap(b)
			views := b.Views
			if global {
				views = []string{""}
			}
			for _, view := range views {
				for _, key := range b.Keys {
					out = append(out, Registration{View: view, Key: key, Mod: b.Mod, Handler: h})
				}
			}
		}
	}
	return out
}

func (k *Keymap) wrap(b *Binding) func(*gocui.Gui, *gocui.View) error {
	return func(*gocui.Gui, *gocui.View) error {
		if b.Global() && !b.InPopup && k.modal() {
			return nil
		}
		if !b.applies() {
			return gocui.ErrKeybindingNotHandled
		}
		return b.Handler()
	}
}

// Apply installs all bindings on g (see Registrations for the order), and
// wraps g.ErrorHandler so that a key no binding takes is not an error:
// gocui hands ErrKeybindingNotHandled to MainLoop, which would exit.
func (k *Keymap) Apply(g *gocui.Gui) error {
	for _, b := range k.bindings {
		if b.Handler == nil && len(b.Keys) > 0 {
			return fmt.Errorf("binding %v on views %q has no handler", b.Keys, b.Views)
		}
	}
	for _, r := range k.Registrations() {
		if err := g.SetKeybinding(r.View, r.Key, r.Mod, r.Handler); err != nil {
			return fmt.Errorf("binding %v on view %q: %w", r.Key, r.View, err)
		}
	}
	prev := g.ErrorHandler
	g.ErrorHandler = func(err error) error {
		if errors.Is(err, gocui.ErrKeybindingNotHandled) {
			return nil
		}
		if prev != nil {
			return prev(err)
		}
		return err
	}
	return nil
}

// Hints returns the status bar hints for view: those of its own bindings
// first, then those of global bindings, each only while it applies.
func (k *Keymap) Hints(view string) []string {
	var out []string
	modal := k.modal()
	for _, global := range []bool{false, true} {
		for _, b := range k.bindings {
			if b.Global() != global || (!global && !b.on(view)) {
				continue
			}
			if global && modal && !b.InPopup {
				continue
			}
			if h := b.hint(); h != "" && b.applies() {
				out = append(out, h)
			}
		}
	}
	return out
}

// Section is one group of the help screen.
type Section struct {
	Name     string
	Bindings []Binding
}

// Sections returns the described bindings of the given views ("" for the
// global ones) grouped by Section, in registration order, for apps that
// render help their own way. A binding on several views is listed once.
func (k *Keymap) Sections(views ...string) []Section {
	var out []Section
	idx := map[string]int{}
	for _, b := range k.bindings {
		if b.Description == "" || !wanted(b, views) {
			continue
		}
		i, ok := idx[b.Section]
		if !ok {
			i = len(out)
			idx[b.Section] = i
			out = append(out, Section{Name: b.Section})
		}
		out[i].Bindings = append(out[i].Bindings, *b)
	}
	return out
}

func wanted(b *Binding, views []string) bool {
	for _, v := range views {
		if (v == "" && b.Global()) || (v != "" && b.on(v)) {
			return true
		}
	}
	return false
}

// Help renders Sections as text: a bold heading per section, then one line
// per binding with the labels aligned.
func (k *Keymap) Help(views ...string) string {
	secs := k.Sections(views...)
	width := 0
	for _, s := range secs {
		for _, b := range s.Bindings {
			width = max(width, StringWidth(b.Label))
		}
	}
	var sb strings.Builder
	for i, s := range secs {
		if i > 0 {
			sb.WriteString("\n")
		}
		if s.Name != "" {
			sb.WriteString(Bold(s.Name) + "\n")
		}
		for _, b := range s.Bindings {
			fmt.Fprintf(&sb, "  %s  %s\n", PadRight(b.Label, width), b.Description)
		}
	}
	return sb.String()
}
