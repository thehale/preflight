// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"errors"
	"io"
	"os"

	"github.com/thehale/preflight/internal/collect"
	"github.com/thehale/preflight/internal/flags"
	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/runner"
	"github.com/thehale/preflight/machine"
)

func check(args []string) (int, error) {
	fix, rest, unfixed := flags.Option(args, "--fix")
	on, _, rest, unnamed := destination(rest)
	usage := exactly(rest, 2)

	if err := errors.Join(unfixed, unnamed, usage); err == nil {
		row := run.NewCheck(rest[0], rest[1])
		row.Fix, row.Remote = fix, on
		return declare(row)
	} else {
		return 2, err
	}
}

func destination(args []string) (run.Remote, string, []string, error) {
	named, rest, unnamed := flags.Option(args, "--remote")
	setup, rest, unset := flags.Option(rest, "--remote-setup")
	return run.On(machine.Named(named, setup)), named, rest, errors.Join(unnamed, unset)
}

func declare(check *run.Check) (int, error) {
	if group := collect.Current(); group == "" {
		return runner.Bare(check), nil
	} else {
		return status(collect.Check(group, check))
	}
}

func status(err error) (int, error) {
	if err == nil {
		return 0, nil
	} else {
		return 1, err
	}
}

func group(args []string) (int, error) {
	on, named, rest, err := destination(args)
	heredoc := len(rest) == 1 && named == ""

	if err == nil && (heredoc || len(rest) == 2) {
		return inRun(func(parent string) (int, error) {
			return gather(parent, run.NewGroup(rest[0], append(rest, "")[1]), on)
		})
	} else {
		return 2, errors.Join(err, errUsage)
	}
}

func inRun(declares func(parent string) (int, error)) (int, error) {
	if parent := collect.Current(); parent == "" {
		return 2, errors.New("declare this inside a script that preflight run collects")
	} else {
		return declares(parent)
	}
}

func gather(parent string, group *run.Group, on run.Remote) (int, error) {
	group.Remote = on
	if body, err := body(group.Detail); err == nil {
		stop := process.Listen()
		defer stop.Rethrow()
		return collect.Group(parent, group, body, stop)
	} else {
		return 1, err
	}
}

func body(command string) (string, error) {
	if command == "" {
		body, err := io.ReadAll(os.Stdin)
		return string(body), err
	} else {
		return command, nil
	}
}

func skip(args []string) (int, error) {
	if err := exactly(args, 2); err == nil {
		return inRun(func(parent string) (int, error) { return status(run.Add(parent, run.NewSkip(args[0], args[1]))) })
	} else {
		return 2, err
	}
}
