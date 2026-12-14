package gocuikit

import (
	"fmt"
	"strings"
)

// ListState is the selection and scroll position of a list rendered in a
// window of Height rows. It is pure state, independent of gocui, so the
// scrolling rules can be tested on their own.
type ListState struct {
	// Selected is the index of the selected row, -1 when the list is empty.
	Selected int
	// Origin is the index of the first visible row.
	Origin int
}

// NewListState returns the state of an empty list.
func NewListState() ListState { return ListState{Selected: -1} }

// Clamp brings the state back into range for n rows shown in a window of
// height rows, scrolling only as far as needed to keep the selection
// visible.
func (s *ListState) Clamp(n, height int) {
	if n <= 0 {
		s.Selected, s.Origin = -1, 0
		return
	}
	if height < 1 {
		height = 1
	}
	s.Selected = clamp(s.Selected, 0, n-1)
	if s.Selected < s.Origin {
		s.Origin = s.Selected
	}
	if s.Selected >= s.Origin+height {
		s.Origin = s.Selected - height + 1
	}
	// Do not leave empty space at the bottom when rows could fill it.
	s.Origin = clamp(s.Origin, 0, max(0, n-height))
}

// Select moves the selection to i.
func (s *ListState) Select(i, n, height int) {
	s.Selected = i
	s.Clamp(n, height)
}

// Move moves the selection by delta rows (negative is up).
func (s *ListState) Move(delta, n, height int) {
	if n <= 0 {
		s.Clamp(n, height)
		return
	}
	s.Select(max(s.Selected, 0)+delta, n, height)
}

// Reanchor selects newSel after the underlying rows changed, keeping the
// selected row at the same screen line where possible, so the list does not
// visually jump when rows appear or disappear above it.
func (s *ListState) Reanchor(newSel, n, height int) {
	offset := s.Selected - s.Origin
	if s.Selected < 0 || offset < 0 {
		offset = 0
	}
	s.Selected = newSel
	s.Origin = newSel - offset
	s.Clamp(n, height)
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// List holds the items of a list panel, the subset that matches a filter,
// and the selection and scroll position over that subset. Items are
// identified by a key, so the selection stays on the same item when the
// items are reloaded or the filter changes. It is pure state, independent
// of gocui.
type List[T any] struct {
	// State is the selection and scroll position over the shown items.
	State ListState
	// Height is the number of visible rows, set by the layout; scrolling
	// uses it. Apps that let gocui scroll can leave it 0.
	Height int

	items  []T
	shown  []int // indices into items that match the filter
	filter string
	key    func(T) string
	match  func(item T, query string) bool
}

// NewList returns an empty list. key identifies an item; match reports
// whether an item matches a filter query, which is lower-cased, trimmed and
// never empty. A nil match shows every item.
func NewList[T any](key func(T) string, match func(item T, query string) bool) *List[T] {
	return &List[T]{State: NewListState(), key: key, match: match}
}

func (l *List[T]) height() int { return max(l.Height, 1) }

// Set replaces the items. The selection stays on the same item, at the
// same screen line where possible; if that item is gone it stays at the
// same position.
func (l *List[T]) Set(items []T) {
	prev, ok := l.Selected()
	l.items = items
	l.refilter()
	if !ok {
		l.State.Clamp(len(l.shown), l.height())
		return
	}
	if i := l.indexOf(l.key(prev)); i >= 0 {
		l.State.Reanchor(i, len(l.shown), l.height())
		return
	}
	l.State.Clamp(len(l.shown), l.height())
}

// SetFilter changes the filter. The selection stays on the same item if it
// still matches, else it moves to the first one.
func (l *List[T]) SetFilter(f string) {
	prev, ok := l.Selected()
	l.filter = f
	l.refilter()
	l.State.Selected = 0
	if ok {
		if i := l.indexOf(l.key(prev)); i >= 0 {
			l.State.Selected = i
		}
	}
	l.State.Clamp(len(l.shown), l.height())
}

// Filter returns the current filter text.
func (l *List[T]) Filter() string { return l.filter }

func (l *List[T]) refilter() {
	q := strings.ToLower(strings.TrimSpace(l.filter))
	l.shown = l.shown[:0]
	for i, it := range l.items {
		if q == "" || l.match == nil || l.match(it, q) {
			l.shown = append(l.shown, i)
		}
	}
}

func (l *List[T]) indexOf(key string) int {
	for i, idx := range l.shown {
		if l.key(l.items[idx]) == key {
			return i
		}
	}
	return -1
}

// SelectKey selects the shown item with the given key and reports whether
// there is one.
func (l *List[T]) SelectKey(key string) bool {
	i := l.indexOf(key)
	if i < 0 {
		return false
	}
	l.State.Select(i, len(l.shown), l.height())
	return true
}

// Selected returns the selected item; ok is false when nothing is shown.
func (l *List[T]) Selected() (item T, ok bool) {
	i := l.State.Selected
	if i < 0 || i >= len(l.shown) {
		return item, false
	}
	return l.items[l.shown[i]], true
}

// Index returns the position of the selection among the shown items, -1
// when nothing is shown.
func (l *List[T]) Index() int {
	if len(l.shown) == 0 {
		return -1
	}
	return l.State.Selected
}

// Select selects the shown item at position i (clamped).
func (l *List[T]) Select(i int) { l.State.Select(i, len(l.shown), l.height()) }

// Move moves the selection by delta shown items (negative is up), clamped.
func (l *List[T]) Move(delta int) { l.State.Move(delta, len(l.shown), l.height()) }

// Len is the number of shown items.
func (l *List[T]) Len() int { return len(l.shown) }

// At returns the shown item at position i.
func (l *List[T]) At(i int) T { return l.items[l.shown[i]] }

// Items returns all items, matching the filter or not.
func (l *List[T]) Items() []T { return l.items }

// Footer is the "x of y" counter for a view's bottom border, "" when
// nothing is shown.
func (l *List[T]) Footer() string {
	if len(l.shown) == 0 {
		return ""
	}
	return fmt.Sprintf("%d of %d", l.State.Selected+1, len(l.shown))
}
