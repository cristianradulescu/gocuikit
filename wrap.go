package gocuikit

import (
	"strings"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

// segment is a run of text in one SGR style ("" for none).
type segment struct{ style, text string }

// word is a space-free run of text, possibly in several styles.
type word []segment

func (w word) width() int {
	n := 0
	for _, s := range w {
		n += uniseg.StringWidth(s.text)
	}
	return n
}

func (w word) String() string {
	var b strings.Builder
	for _, s := range w {
		if s.style == "" {
			b.WriteString(s.text)
		} else {
			b.WriteString(s.style + s.text + reset)
		}
	}
	return b.String()
}

// firstWidth is the width of w's first grapheme cluster.
func (w word) firstWidth() int {
	for _, s := range w {
		if s.text != "" {
			_, _, width, _ := uniseg.FirstGraphemeClusterInString(s.text, -1)
			return width
		}
	}
	return 0
}

// cut splits w after n cells, between grapheme clusters; a cluster that
// would straddle the cut goes to the tail.
func (w word) cut(n int) (head, tail word) {
	for _, s := range w {
		if n <= 0 {
			tail = append(tail, s)
			continue
		}
		var h strings.Builder
		rest := s.text
		for g := uniseg.NewGraphemes(s.text); g.Next(); {
			if g.Width() > n {
				break
			}
			h.WriteString(g.Str())
			n -= g.Width()
			rest = s.text[h.Len():]
		}
		if h.Len() > 0 {
			head = append(head, segment{s.style, h.String()})
		}
		if rest != "" {
			tail = append(tail, segment{s.style, rest})
			n = 0
		}
	}
	return head, tail
}

// words splits styled text at spaces, tracking the active SGR style. A
// style ends at the next full reset ("\x1b[0m", as Color writes it); a new
// style before that replaces it.
func words(s string) []word {
	var out []word
	var cur word
	style := ""
	for i := 0; i < len(s); {
		if s[i] == '\x1b' {
			if m := ansiRE.FindStringIndex(s[i:]); m != nil && m[0] == 0 {
				code := s[i : i+m[1]]
				if code == reset || code == "\x1b[m" {
					style = ""
				} else {
					style = code
				}
				i += m[1]
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		text := s[i : i+size]
		i += size
		if r == ' ' {
			if len(cur) > 0 {
				out = append(out, cur)
				cur = nil
			}
			continue
		}
		if n := len(cur); n > 0 && cur[n-1].style == style {
			cur[n-1].text += text
		} else {
			cur = append(cur, segment{style, text})
		}
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

// WrapStyled word-wraps text that may contain SGR styling: the first line
// holds at most first cells, later ones at most rest. A style that spans a
// line break is closed at the end of the line and reopened on the next, so
// each line renders on its own. Runs of spaces collapse to one. A word
// longer than a line is split after a '/', '-', ',' or ':' in the second
// half of the line if it has one (paths, lists), else at the line's end.
func WrapStyled(text string, first, rest int) []string {
	var lines []string
	var cur []string
	curW, limit := 0, max(first, 1)
	emit := func() {
		lines = append(lines, strings.Join(cur, " "))
		cur, curW, limit = nil, 0, max(rest, 1)
	}
	for _, w := range words(text) {
		for len(w) > 0 {
			need := w.width()
			if curW > 0 {
				need++
			}
			if curW+need <= limit {
				cur = append(cur, w.String())
				curW += need
				break
			}
			if curW > 0 {
				emit()
				continue
			}
			head, tail := w.cut(breakPoint(w, limit))
			if len(head) == 0 { // its first cluster is wider than a line: it gets one of its own
				head, tail = w.cut(w.firstWidth())
			}
			if len(head) == 0 { // nothing to cut (zero-width text): keep it whole
				cur = append(cur, w.String())
				emit()
				break
			}
			cur = append(cur, head.String())
			curW = head.width()
			emit()
			w = tail
		}
	}
	if len(cur) > 0 || len(lines) == 0 {
		lines = append(lines, strings.Join(cur, " "))
	}
	return lines
}

// breakPoint picks where (in cells) to split a word wider than limit.
func breakPoint(w word, limit int) int {
	pos, best := 0, 0
	for _, s := range w {
		for g := uniseg.NewGraphemes(s.text); g.Next(); {
			pos += g.Width()
			if pos > limit {
				break
			}
			if pos > limit/2 && strings.ContainsAny(g.Str(), "/-,:") {
				best = pos
			}
		}
	}
	if best > 0 {
		return best
	}
	return limit
}

// IndentWrap fits one line of styled text into width cells. A line that
// fits is returned unchanged; a longer one is wrapped with WrapStyled, every
// line keeping the original leading spaces and continuation lines getting
// extra more. The lines are joined with "\n".
func IndentWrap(line string, width, extra int) string {
	if width <= 0 || StringWidth(line) <= width {
		return line
	}
	plain := StripANSI(line)
	lead := len(plain) - len(strings.TrimLeft(plain, " "))
	pad := strings.Repeat(" ", lead)
	lines := WrapStyled(line, width-lead, width-lead-extra)
	for i := range lines {
		if i == 0 {
			lines[i] = pad + lines[i]
		} else {
			lines[i] = pad + strings.Repeat(" ", extra) + lines[i]
		}
	}
	return strings.Join(lines, "\n")
}
