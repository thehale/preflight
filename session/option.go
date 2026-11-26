// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package session

import (
	"errors"

	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/machine"
)

// An Option is a setting on a check or group, as a flag of preflight check or
// preflight group gives it.
type Option func(*options)

type options struct {
	fix    *string
	remote *run.Remote
	err    error
}

// Fix is the command that fixes what a check finds, as --fix COMMAND gives
// it. A run given --fix runs it in place of the check.
func Fix(command string) Option {
	return func(o *options) {
		if o.fix == nil {
			o.err = errors.Join(o.err, errors.New("only a check has a fix command"))
		} else {
			*o.fix = command
		}
	}
}

// On runs a check or a group's command on m, as --remote and --remote-setup
// do.
func On(m machine.Machine) Option {
	return func(o *options) {
		if o.remote == nil {
			o.err = errors.Join(o.err, errors.New("only a command runs on another machine"))
		} else {
			*o.remote = run.On(m)
		}
	}
}

func apply(given []Option, fix *string, remote *run.Remote) error {
	set := &options{fix: fix, remote: remote}
	for _, option := range given {
		option(set)
	}
	return set.err
}
