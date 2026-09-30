// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"fmt"
	"os"

	"github.com/thehale/preflight/session"
)

func open(options session.Options, printed func(s *session.Session) string) (int, error) {
	s, err := session.Open(os.Environ(), options)
	if err == nil {
		fmt.Print(printed(s))
		return 0, nil
	} else {
		return 2, err
	}
}

func start(args []string) (int, error) {
	options, rest := session.Settings(args)

	if err := exactly(rest, 0); err == nil {
		return open(options, func(s *session.Session) string { return s.Dir() + "\n" })
	} else {
		return 2, err
	}
}
