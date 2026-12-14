// Package termsafe makes untrusted strings safe to print to a terminal.
//
// Much of what a system tool shows is chosen by someone else: a process
// picks its own name, a USB device its product string, a config file or a
// command's stderr can hold anything. Printed raw, an escape sequence in such
// text could restyle or rewrite the screen or drive the terminal, and a
// newline could split a list row so it no longer matches its item. Every
// such string must pass through String (or Lines, for multi-line text)
// before display.
//
// The package has no dependencies, so data packages that must not import a
// UI library can use it too.
package termsafe

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// String returns s with control characters (C0, DEL, C1), invalid UTF-8,
// Unicode format characters (e.g. bidi overrides) and the line and
// paragraph separators U+2028/U+2029 replaced by visible \xNN or
// \u{NNNN} escapes. Printable text, including non-ASCII, is kept as is.
func String(s string) string {
	if isClean(s) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 8)
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size <= 1:
			fmt.Fprintf(&b, `\x%02x`, s[i])
		case r < 0x80 && unsafeRune(r):
			fmt.Fprintf(&b, `\x%02x`, r)
		case unsafeRune(r):
			fmt.Fprintf(&b, `\u{%04x}`, r)
		default:
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
}

// Lines makes multi-line text (command output) safe line by line, keeping
// the line breaks: each line goes through String, and a trailing \r (CRLF
// output) is dropped.
func Lines(s string) string {
	if !strings.ContainsAny(s, "\n\r") {
		return String(s)
	}
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = String(strings.TrimSuffix(l, "\r"))
	}
	return strings.Join(lines, "\n")
}

// Error returns err's message made safe with String; errors often quote
// untrusted text (a file name, a command's output). A nil error is "".
func Error(err error) string {
	if err == nil {
		return ""
	}
	return String(err.Error())
}

func isClean(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c == 0x7f || c >= 0x80 {
			if c >= 0x80 {
				return isCleanSlow(s[i:])
			}
			return false
		}
	}
	return true
}

func isCleanSlow(s string) bool {
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if (r == utf8.RuneError && size <= 1) || unsafeRune(r) {
			return false
		}
		i += size
	}
	return true
}

func unsafeRune(r rune) bool {
	return r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) ||
		unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp)
}
