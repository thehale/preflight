// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package terminal

import (
	"cmp"
	"os"

	"github.com/mattn/go-isatty"
	"golang.org/x/term"

	"github.com/thehale/preflight/internal/run"
)

type Display struct {
	Columns int
}

func (d Display) Live() bool {
	return d.Columns > 0
}

func Of(session string) Display {
	settings, _ := run.Of(session)
	if settings.Verbose {
		return Display{}
	} else {
		return Display{Columns: cmp.Or(settings.Columns, Here().Columns)}
	}
}

func Here() Display {
	if attached() {
		return Display{Columns: width()}
	} else {
		return Display{}
	}
}

func attached() bool {
	return isatty.IsTerminal(os.Stdout.Fd()) || isatty.IsCygwinTerminal(os.Stdout.Fd())
}

func width() int {
	if columns, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && columns > 0 {
		return columns
	} else {
		return 80
	}
}
