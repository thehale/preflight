// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"strconv"

	"github.com/thehale/preflight/session"
)

func finish(args []string) (int, error) {
	code, invalid := strconv.Atoi(append(args, "0")[0])

	if len(args) > 1 || invalid != nil {
		return 2, errUsage
	} else {
		return current(func(s *session.Session) (int, error) { return s.Finish(code), nil })
	}
}
