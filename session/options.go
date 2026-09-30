// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package session

import "github.com/thehale/preflight/internal/flags"

type Options struct {
	Name             string
	SkipsAreFailures bool
	Verbose          bool
}

func Settings(args []string) (Options, []string) {
	var options Options
	options.SkipsAreFailures, args = flags.Toggle(args, "--skips-are-failures")
	options.Verbose, args = flags.Toggle(args, "--verbose")
	return options, args
}
