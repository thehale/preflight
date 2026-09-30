// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"errors"

	"github.com/thehale/preflight/internal/flags"
	"github.com/thehale/preflight/machine"
	"github.com/thehale/preflight/session"
)

func check(args []string) (int, error) {
	return run(args, (*session.Session).Check)
}

func run(args []string, runs func(s *session.Session, name, command string) error) (int, error) {
	named, rest, unnamed := flags.Option(args, "--remote")
	setup, rest, unset := flags.Option(rest, "--remote-setup")
	usage := exactly(rest, 2)

	if err := errors.Join(unnamed, unset, usage); err == nil {
		on := machine.Named(named, setup)
		return current(func(s *session.Session) (int, error) { return status(runs(s.On(on), rest[0], rest[1])) })
	} else {
		return 2, err
	}
}

func group(args []string) (int, error) {
	return run(args, (*session.Session).Group)
}
