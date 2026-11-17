// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"fmt"
	"os"
	"slices"

	"github.com/thehale/preflight/internal/flags"
	"github.com/thehale/preflight/session"
)

func initialize(args []string) (int, error) {
	own, theirs := split(args)
	options, rest := session.Settings(theirs)

	if options, err := named(options, own); err == nil {
		return open(options, func(s *session.Session) string { return s.Shim(rest) })
	} else {
		return 2, err
	}
}

func split(args []string) ([]string, []string) {
	if at := slices.Index(args, "--"); at >= 0 {
		return args[:at], args[at+1:]
	} else {
		return args, nil
	}
}

func named(options session.Options, args []string) (session.Options, error) {
	name, extra, err := flags.Option(args, "--name")
	options.Name = name

	if err == nil {
		return options, exactly(extra, 0)
	} else {
		return options, err
	}
}

func open(options session.Options, printed func(s *session.Session) string) (int, error) {
	s, err := session.Open(os.Environ(), options)
	if err == nil {
		fmt.Print(printed(s))
		return 0, nil
	} else {
		return 1, err
	}
}

func start(args []string) (int, error) {
	options, rest := session.Settings(args)

	if options, err := named(options, rest); err == nil {
		return open(options, func(s *session.Session) string { return s.Dir() + "\n" })
	} else {
		return 2, err
	}
}
