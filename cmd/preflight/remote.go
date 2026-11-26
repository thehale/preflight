// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"errors"
	"slices"

	"github.com/thehale/preflight/internal/flags"
	"github.com/thehale/preflight/machine"
)

func relay(args []string) (int, error) {
	own, theirs := split(args)
	setup, named, unset := flags.Option(own, "--setup")
	usage := exactly(named, 1)

	if err := errors.Join(unset, usage, wanted(theirs)); err == nil {
		return machine.Named(named[0], setup).Exec(theirs...), nil
	} else {
		return 2, err
	}
}

func wanted(command []string) error {
	if len(command) > 0 {
		return nil
	} else {
		return errUsage
	}
}

func split(args []string) ([]string, []string) {
	if at := slices.Index(args, "--"); at >= 0 {
		return args[:at], args[at+1:]
	} else {
		return args, nil
	}
}
