// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import "github.com/thehale/preflight/session"

func check(args []string) (int, error) {
	return run(args, (*session.Session).Check)
}

func run(args []string, runs func(s *session.Session, name, command string) error) (int, error) {
	if err := exactly(args, 2); err == nil {
		return current(func(s *session.Session) (int, error) { return status(runs(s, args[0], args[1])) })
	} else {
		return 2, err
	}
}

func group(args []string) (int, error) {
	return run(args, (*session.Session).Group)
}
