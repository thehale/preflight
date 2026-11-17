// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"os"

	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/session"
)

func watch(args []string) (int, error) {
	if err := exactly(args, 0); err == nil {
		return current(recorded)
	} else {
		return 2, err
	}
}

func recorded(s *session.Session) (int, error) {
	err := s.ActiveRow().Watch(os.Stdin)
	return process.Outcome(0, err), err
}
