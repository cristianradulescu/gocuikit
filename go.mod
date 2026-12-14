module github.com/cristianradulescu/gocuikit

go 1.26.0

// gocui is lazygit's fork. It has not tagged a release since v0.3.0 (an old
// termbox-based one), so it is pinned to a commit of its master branch.
require (
	github.com/jesseduffield/gocui v0.3.1-0.20260331125330-c81715e95462
	github.com/rivo/uniseg v0.4.7
)

require (
	github.com/gdamore/tcell/v2 v2.13.5
	go.yaml.in/yaml/v3 v3.0.5
)

require (
	github.com/BurntSushi/toml v1.4.1-0.20240526193622-a339e1f7089c // indirect
	github.com/gdamore/encoding v1.0.1 // indirect
	github.com/go-errors/errors v1.0.2 // indirect
	github.com/lucasb-eyer/go-colorful v1.3.0 // indirect
	golang.org/x/exp/typeparams v0.0.0-20231108232855-2478ac86f678 // indirect
	golang.org/x/mod v0.41.0 // indirect
	golang.org/x/sync v0.23.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
	golang.org/x/term v0.38.0 // indirect
	golang.org/x/text v0.32.0 // indirect
	golang.org/x/tools v0.51.0 // indirect
	honnef.co/go/tools v0.8.2 // indirect
)

tool honnef.co/go/tools/cmd/staticcheck
