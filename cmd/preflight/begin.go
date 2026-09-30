// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"strconv"

	"github.com/thehale/preflight/session"
)

func begin(args []string) (int, error) {
	name, detail := append(args, "")[0], append(args, "", "")[1]

	if len(args) == 1 || len(args) == 2 {
		return current(func(s *session.Session) (int, error) { return status(s.NewCheck(name, detail).Begin()) })
	} else {
		return 2, errUsage
	}
}

func status(err error) (int, error) {
	if err == nil {
		return 0, nil
	} else {
		return 2, err
	}
}

func end(args []string) (int, error) {
	err := exactly(args, 1)
	code, invalid := strconv.Atoi(append(args, "")[0])

	if err == nil && invalid == nil {
		return current(func(s *session.Session) (int, error) { return status(s.ActiveRow().End(code)) })
	} else {
		return 2, errUsage
	}
}

func skip(args []string) (int, error) {
	if err := exactly(args, 2); err == nil {
		return current(func(s *session.Session) (int, error) { return status(s.Skip(args[0], args[1])) })
	} else {
		return 2, err
	}
}
