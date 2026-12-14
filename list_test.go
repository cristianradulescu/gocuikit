package gocuikit

import (
	"strings"
	"testing"
)

type item struct{ name, kind string }

func newItems() *List[item] {
	return NewList(func(i item) string { return i.name },
		func(i item, q string) bool { return strings.Contains(i.name, q) })
}

func names(l *List[item]) string {
	var out []string
	for i := range l.Len() {
		out = append(out, l.At(i).name)
	}
	return strings.Join(out, ",")
}

func TestListKeepsSelectionByKey(t *testing.T) {
	l := newItems()
	if _, ok := l.Selected(); ok || l.Footer() != "" || l.Index() != -1 {
		t.Fatal("empty list has a selection")
	}
	l.Set([]item{{"ext4", ""}, {"nvme", ""}, {"snd", ""}, {"usb", ""}})
	if it, _ := l.Selected(); it.name != "ext4" {
		t.Fatalf("first set selects %q", it.name)
	}
	l.Move(2)
	// Reload with an item added above: still on snd.
	l.Set([]item{{"btusb", ""}, {"ext4", ""}, {"nvme", ""}, {"snd", ""}, {"usb", ""}})
	if it, _ := l.Selected(); it.name != "snd" || l.Footer() != "4 of 5" {
		t.Errorf("after reload: %q %s", it.name, l.Footer())
	}
	// The selected item disappears: the selection stays at its position.
	l.Set([]item{{"btusb", ""}, {"ext4", ""}, {"nvme", ""}, {"usb", ""}})
	if it, _ := l.Selected(); it.name != "usb" {
		t.Errorf("after removal: %q", it.name)
	}
}

func TestListFilter(t *testing.T) {
	l := newItems()
	l.Set([]item{{"snd_hda", ""}, {"nvme", ""}, {"snd_usb", ""}, {"usbhid", ""}})
	l.SelectKey("snd_usb")
	l.SetFilter("  USB ")
	if got := names(l); got != "snd_usb,usbhid" {
		t.Errorf("shown = %s", got)
	}
	if it, _ := l.Selected(); it.name != "snd_usb" {
		t.Errorf("filter kept selection on %q", it.name)
	}
	l.SetFilter("nvme") // selection does not match: first shown
	if it, _ := l.Selected(); it.name != "nvme" {
		t.Errorf("selected %q", it.name)
	}
	l.SetFilter("zzz")
	if _, ok := l.Selected(); ok || l.Len() != 0 {
		t.Error("nothing matches, yet something is selected")
	}
	l.SetFilter("")
	if l.Len() != 4 || l.Filter() != "" || len(l.Items()) != 4 {
		t.Errorf("cleared filter shows %d", l.Len())
	}
	if l.SelectKey("missing") {
		t.Error("SelectKey found a missing key")
	}
}

func TestListScrollsWithHeight(t *testing.T) {
	l := newItems()
	var items []item
	for _, n := range strings.Split("a b c d e f g h i j", " ") {
		items = append(items, item{n, ""})
	}
	l.Height = 3
	l.Set(items)
	l.Move(5)
	if l.State.Selected != 5 || l.State.Origin != 3 {
		t.Errorf("state = %+v", l.State)
	}
	// A new item above keeps the selection on the same screen line.
	l.Set(append([]item{{"0", ""}}, items...))
	if l.State.Selected != 6 || l.State.Origin != 4 {
		t.Errorf("after insert: %+v", l.State)
	}
}

func TestWrapStyled(t *testing.T) {
	red := Color("one two three", FgRed)
	lines := WrapStyled("x "+red+" four", 9, 9)
	want := []string{"x " + Color("one", FgRed) + " " + Color("two", FgRed), Color("three", FgRed), "four"}
	if strings.Join(lines, "|") != strings.Join(want, "|") {
		t.Errorf("lines = %q\nwant    %q", lines, want)
	}
	// A long path breaks after a '/' in the second half of the line.
	got := WrapStyled("/lib/modules/7.0.0/kernel/drivers", 15, 15)
	if strings.Join(got, "|") != "/lib/modules/|7.0.0/kernel/|drivers" {
		t.Errorf("path = %q", got)
	}
	// Widths count cells: each CJK character takes two.
	got = WrapStyled("日本語 テキスト", 6, 6)
	if strings.Join(got, "|") != "日本語|テキス|ト" {
		t.Errorf("wide = %q", got)
	}
	// A cluster wider than the line gets a line of its own.
	if got := WrapStyled("日本", 1, 1); strings.Join(got, "|") != "日|本" {
		t.Errorf("narrow = %q", got)
	}
	if got := WrapStyled("", 5, 5); len(got) != 1 || got[0] != "" {
		t.Errorf("empty = %q", got)
	}
}

func TestIndentWrap(t *testing.T) {
	if got := IndentWrap("  short", 20, 4); got != "  short" {
		t.Errorf("fits: %q", got)
	}
	got := IndentWrap("  alias: pci:v00008086d* usb:v1234p*", 21, 4)
	want := "  alias:\n      pci:v00008086d*\n      usb:v1234p*"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
