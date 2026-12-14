package gocuikit_test

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jesseduffield/gocui"

	"github.com/cristianradulescu/gocuikit"
)

// A minimal app: one list view, a help popup on '?', and q to quit. The
// keymap drives the keybindings, the status bar hints and the help text.
func Example() {
	g, err := gocui.NewGui(gocui.NewGuiOpts{OutputMode: gocui.OutputTrue})
	if err != nil {
		panic(err)
	}
	defer g.Close()

	stack := gocuikit.NewStack(g)
	help := &gocuikit.Popup{Name: "help", Title: "Help", Stack: stack}
	km := &gocuikit.Keymap{Modal: stack.Active}
	km.Add(
		gocuikit.Binding{
			Keys: []any{'q'}, Handler: func() error { return gocui.ErrQuit },
			Label: "q", Description: "quit", Hint: "q quit",
		},
		gocuikit.Binding{
			Keys: []any{'?'}, Handler: func() error { return help.Open(km.Help("", "main")) },
			Label: "?", Description: "show this help", Hint: "? help",
		},
	)
	km.Add(help.Bindings('q', gocui.KeyEsc)...)

	g.SetManagerFunc(func(g *gocui.Gui) error {
		maxX, maxY := g.Size()
		v, created, err := gocuikit.SetView(g, "main", gocuikit.Rect{X0: 0, Y0: 0, X1: maxX - 1, Y1: maxY - 2})
		if err != nil {
			return err
		}
		if created {
			if _, err := g.SetCurrentView("main"); err != nil {
				return err
			}
		}
		v.Subtitle = strings.Join(km.Hints("main"), "  ")
		return stack.Layout(g) // last, so popups stay on top
	})
	if err := km.Apply(g); err != nil {
		panic(err)
	}
	if err := g.MainLoop(); err != nil && err != gocui.ErrQuit {
		panic(err)
	}
}

func ExampleList() {
	type proc struct {
		PID  string
		Name string
	}
	l := gocuikit.NewList(
		func(p proc) string { return p.PID },
		func(p proc, q string) bool { return strings.Contains(p.Name, q) },
	)
	l.Height = 10
	l.Set([]proc{{"1", "init"}, {"42", "sshd"}, {"77", "bash"}})
	l.SelectKey("77")

	// The selection follows the item, not the position.
	l.Set([]proc{{"42", "sshd"}, {"77", "bash"}})
	p, _ := l.Selected()
	fmt.Println(p.Name, l.Footer())

	l.SetFilter("sh")
	fmt.Println(l.Len(), l.Footer())
	// Output:
	// bash 2 of 2
	// 2 2 of 2
}

func ExampleTruncate() {
	fmt.Println(gocuikit.Truncate("hello, world", 8))
	fmt.Println(gocuikit.TruncateMiddle("192.168.100.200:8080", 12))
	fmt.Printf("[%s]\n", gocuikit.Fit("日本語のテキスト", 9))
	// Output:
	// hello, …
	// 192.16…:8080
	// [日本語の…]
}

func ExampleWrapStyled() {
	text := "status: " + gocuikit.Color("all checks passed", gocuikit.FgGreen)
	for _, line := range gocuikit.WrapStyled(text, 16, 16) {
		fmt.Printf("%q\n", line)
	}
	// Output:
	// "status: \x1b[32mall\x1b[0m"
	// "\x1b[32mchecks\x1b[0m \x1b[32mpassed\x1b[0m"
}

func ExampleJoinStatus() {
	fmt.Println(gocuikit.JoinStatus("12 items", []string{"/ filter", "? help", "q quit"}, 30))
	fmt.Println(gocuikit.JoinStatus("12 items", []string{"/ filter", "? help", "q quit"}, 20))
	// Output:
	// 12 items      / filter  ? help
	// 12 items    / filter
}

// An app reads the theme from its own config file, in lazygit's format,
// with whatever decoder it uses (encoding/json here; a YAML or TOML library
// works the same through the struct tags).
func ExampleThemeConfig() {
	var cfg struct {
		Theme gocuikit.ThemeConfig `json:"theme"`
	}
	data := `{"theme": {"activeBorderColor": ["cyan", "bold"], "optionsTextColor": ["#5f87af"]}}`
	if err := json.Unmarshal([]byte(data), &cfg); err != nil {
		panic(err)
	}
	theme, err := cfg.Theme.Theme()
	if err != nil {
		panic(err) // names each key that does not parse
	}
	// theme.Apply(g) colours the frames; stack.Theme = theme styles the
	// popups; theme.ApplyView(v) styles the app's own views.
	fmt.Printf("%q\n", theme.Options.Render("? help"))
	// Output:
	// "\x1b[38;2;95;135;175m? help\x1b[0m"
}

// A built-in theme with one key overridden.
func ExampleThemeNames() {
	fmt.Println(gocuikit.ThemeNames())
	theme, err := gocuikit.ThemeConfig{
		Preset:            "tokyonight",
		ActiveBorderColor: []string{"magenta", "bold"},
	}.Theme()
	if err != nil {
		panic(err)
	}
	fmt.Printf("%q\n", theme.ActiveBorder.Render("focused"))
	fmt.Printf("%q\n", theme.SelectedLine.Render("selected"))
	// Output:
	// [catppuccin-frappe catppuccin-latte catppuccin-macchiato catppuccin-mocha dracula gruvbox-dark nord tokyonight tokyonight-day tokyonight-moon tokyonight-storm]
	// "\x1b[1;35mfocused\x1b[0m"
	// "\x1b[48;2;40;52;87mselected\x1b[0m"
}
