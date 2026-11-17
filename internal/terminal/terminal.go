// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package terminal

import (
	"cmp"
	"fmt"
	"os"
	"regexp"

	"github.com/mattn/go-isatty"
	"golang.org/x/term"

	"github.com/thehale/preflight/internal/run"
)

type Display struct {
	Columns int
	Color   bool
}

func (d Display) Live() bool {
	return d.Columns > 0
}

var colors = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func (d Display) Print(text string) {
	if d.Color {
		fmt.Print(text)
	} else {
		fmt.Print(Plain(text))
	}
}

func Plain(text string) string {
	return colors.ReplaceAllString(text, "")
}

func Of(session string) Display {
	settings, _ := run.Of(session)
	here := Here()
	color := settings.Color || here.Color

	if settings.Verbose {
		return Display{Color: color}
	} else {
		return Display{Columns: cmp.Or(settings.Columns, here.Columns), Color: color}
	}
}

func Here() Display {
	if attached() {
		return Display{Columns: width(), Color: os.Getenv("NO_COLOR") == ""}
	} else {
		return Display{}
	}
}

func attached() bool {
	return IsTerminal(os.Stdout) && os.Getenv("TERM") != "dumb"
}

func IsTerminal(file *os.File) bool {
	return isatty.IsTerminal(file.Fd()) || isatty.IsCygwinTerminal(file.Fd())
}

func width() int {
	if columns, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && columns > 0 {
		return columns
	} else {
		return 80
	}
}
