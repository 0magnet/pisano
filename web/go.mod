module github.com/0magnet/pisano/web

go 1.27.0

require (
	charm.land/bubbletea/v2 v2.4.1
	github.com/0magnet/afero v1.15.1-0.20261003211811-482680d00992
	github.com/0magnet/calvin v0.0.1-0.20261209190639-8ddf7a030c9a
	github.com/0magnet/desk v0.0.3-0.20261226115535-7dfc2f785d8e
	github.com/0magnet/desk/panes v0.0.1-0.20261226115535-7dfc2f785d8e
	github.com/0magnet/pisano v0.0.0-20261226114836-1e0415dd3d61
	github.com/0magnet/websh v0.0.1-0.20261226115145-db2d6423c71e
	github.com/charmbracelet/colorprofile v0.4.3
	github.com/fatih/color v1.19.0
	mvdan.cc/sh/v3 v3.15.0
)

require (
	github.com/0magnet/bottle v0.0.1-0.20261215212404-2f365bc61770 // indirect
	github.com/0magnet/u-root v0.16.1-0.20261223200536-a9545dcd90f3 // indirect
	github.com/0magnet/winbox-go v0.0.1-0.20261226114950-4781ba1ead5d // indirect
	github.com/0magnet/xterm-go v0.0.1-0.20261222043803-6fa4fe1f35f3 // indirect
	github.com/benhoyt/goawk v1.34.0 // indirect
	github.com/bits-and-blooms/bitset v1.30.2 // indirect
	github.com/charmbracelet/ultraviolet v0.0.0-20261216112014-4a8c41abade1 // indirect
	github.com/charmbracelet/x/ansi v0.12.2 // indirect
	github.com/charmbracelet/x/term v0.2.2 // indirect
	github.com/charmbracelet/x/termios v0.1.1 // indirect
	github.com/charmbracelet/x/windows v0.2.2 // indirect
	github.com/clipperhouse/displaywidth v0.11.0 // indirect
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/itchyny/gojq v0.12.21 // indirect
	github.com/itchyny/timefmt-go v0.1.9 // indirect
	github.com/ivanpirog/coloredcobra v1.0.2-0.20261108023330-9f19e1d2ab67 // indirect
	github.com/lucasb-eyer/go-colorful v1.5.0 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	// Held here: from v0.0.27 go-runewidth builds a width lookup table in a
	// package init, and TinyGo evaluates package initialisers at compile time
	// with an interpreter that gives up on it — "interp: running for more than
	// 3m0s, timing out". Nothing here needs what the newer versions added, and
	// the browser build is not worth losing over it. charmbracelet/x/ansi
	// follows it down: v0.11.8 is the release that requires the newer one.
	github.com/mattn/go-runewidth v0.0.34 // indirect
	github.com/muesli/cancelreader v0.2.2 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	github.com/spf13/cobra v1.10.2 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	github.com/xo/terminfo v1.3.2 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/term v0.49.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)
