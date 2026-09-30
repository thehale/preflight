// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"os"
	"strconv"

	"github.com/thehale/preflight/internal/flags"
	"github.com/thehale/preflight/session"
)

func begin(args []string) (int, error) {
	isGroup, rest := flags.Toggle(args, "--group")
	name, detail := append(rest, "")[0], append(rest, "", "")[1]

	if len(rest) == 1 || len(rest) == 2 {
		return current(func(s *session.Session) (int, error) { return status(row(s, isGroup, name, detail).Begin()) })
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

func row(s *session.Session, isGroup bool, name, detail string) *session.Row {
	if isGroup {
		return s.NewGroup(name, detail, os.Getenv("PREFLIGHT_GROUP"))
	} else {
		return s.NewCheck(name, detail)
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
