package termsafe

import (
	"errors"
	"strings"
	"testing"
)

func TestString(t *testing.T) {
	tests := map[string]string{
		"nginx":                     "nginx",
		"python3.12":                "python3.12",
		"café ✓ 日本":                 "café ✓ 日本",
		"evil\x1b[2J\x1b]0;pwn\x07": `evil\x1b[2J\x1b]0;pwn\x07`,
		"tab\there\nnl":             `tab\x09here\x0anl`,
		"del\x7f":                   `del\x7f`,
		"c1\u009bX":                 `c1\u{009b}X`,
		"bidi\u202eexe.txt":         `bidi\u{202e}exe.txt`,
		"bad\xffutf8":               `bad\xffutf8`,
		"":                          "",
	}
	for in, want := range tests {
		if got := String(in); got != want {
			t.Errorf("String(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLines(t *testing.T) {
	tests := map[string]string{
		"":                        "",
		"one line":                "one line",
		"a\nb":                    "a\nb",
		"crlf\r\nline\r\n":        "crlf\nline\n",
		"esc\x1b[31m\nok":         "esc\\x1b[31m\nok",
		"lone\rcarriage":          `lone\x0dcarriage`,
		"tab\tin\nsecond\x07line": "tab\\x09in\nsecond\\x07line",
	}
	for in, want := range tests {
		if got := Lines(in); got != want {
			t.Errorf("Lines(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestError(t *testing.T) {
	if got := Error(nil); got != "" {
		t.Errorf("Error(nil) = %q", got)
	}
	if got, want := Error(errors.New("open \x1b[2Jfile: no such file")), `open \x1b[2Jfile: no such file`; got != want {
		t.Errorf("Error = %q, want %q", got, want)
	}
}

// Strings chosen by hardware or other users: they must stay on one line and
// carry no escape sequence, whatever they contain.
func TestHostileStringsStayOneLineWithoutESC(t *testing.T) {
	for _, in := range []string{
		"USB\x1b]8;;http://evil\x07Keyboard\x1b]8;;\x07",
		"Webcam\nfake row",
		"\x9b31mred C1 CSI (raw byte)",
		"\u009b31mred C1 CSI (rune)",
		"name\u2028line separator\u2029paragraph",
		"rtl\u202egnp.exe",
	} {
		got := String(in)
		if strings.ContainsAny(got, "\x1b\n\r\u009b\u2028\u2029\u202e") {
			t.Errorf("String(%q) = %q still holds a control or format character", in, got)
		}
	}
}
