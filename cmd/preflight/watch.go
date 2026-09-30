// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"os"

	"github.com/thehale/preflight/session"
)

func watch(args []string) (int, error) {
	if err := exactly(args, 0); err == nil {
		return current(func(s *session.Session) (int, error) { return status(s.ActiveRow().Watch(os.Stdin)) })
	} else {
		return 2, err
	}
}
