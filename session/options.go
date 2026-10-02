// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package session

import "github.com/thehale/preflight/internal/flags"

// Options are a session's settings, as preflight's own flags give them.
type Options struct {
	// Name, when set, lets the session join only a parent run of that name.
	Name string
	// SkipsAreFailures makes a skip fail the run, as --skips-are-failures does.
	SkipsAreFailures bool
	// Verbose shows each check's whole output instead of a spinner, as
	// --verbose does.
	Verbose bool
}

// Settings takes preflight's own flags, --skips-are-failures and --verbose, out
// of args, and returns the rest.
func Settings(args []string) (Options, []string) {
	var options Options
	options.SkipsAreFailures, args = flags.Toggle(args, "--skips-are-failures")
	options.Verbose, args = flags.Toggle(args, "--verbose")
	return options, args
}
