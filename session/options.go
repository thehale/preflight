// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package session

type Options struct {
}

func Settings(args []string) (Options, []string) {
	var options Options
	return options, args
}
