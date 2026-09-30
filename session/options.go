// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package session

import "github.com/thehale/preflight/internal/flags"

type Options struct {
	Name             string
	SkipsAreFailures bool
}

func Settings(args []string) (Options, []string) {
	var options Options
	options.SkipsAreFailures, args = flags.Toggle(args, "--skips-are-failures")
	return options, args
}
