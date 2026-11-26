// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package session

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/thehale/preflight/internal/collect"
	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/runner"
)

// Run calls body to collect a run's rows, then runs them and prints their
// summary, as preflight run does for a script, and returns the run's exit
// code. It reads --fix, --verbose and --skips-are-failures from args.
//
// An error from body, or from a group's body, fails the run before any check
// starts.
func Run(args []string, body func(*Group) error) int {
	settings := run.Settings(filepath.Base(os.Args[0]), args)
	rows := &collection{funcs: runner.Funcs{}}

	return runner.Start(settings, func(dir string, stop *process.Stop) int {
		rows.stop = stop
		return rows.gather(dir, body)
	}, rows.funcs)
}

type collection struct {
	funcs runner.Funcs
	stop  *process.Stop
	err   error
}

func (c *collection) gather(dir string, body func(*Group) error) int {
	if err := errors.Join(body(&Group{dir: dir, collection: c}), c.err); err == nil {
		return 0
	} else {
		process.Complain(err)
		return 1
	}
}

// A Group collects the rows of a run, or of a group within one.
type Group struct {
	dir string
	*collection
}

func (g *Group) add(row run.Row) {
	g.err = errors.Join(g.err, run.Add(g.dir, row))
}

// Check declares a check called name, which runs command in a fresh bash, as
// preflight check does inside a group.
func (g *Group) Check(name, command string, options ...Option) {
	check := run.NewCheck(name, command)
	g.declare(check, apply(options, &check.Fix, &check.Remote))
}

func (g *Group) declare(check run.Shelled, err error) {
	if err == nil {
		err = collect.Check(g.dir, check)
	}
	g.err = errors.Join(g.err, err)
}

// CheckFunc declares a check called name, which calls body with this
// process's input and records what it writes to out and the code it returns.
func (g *Group) CheckFunc(name string, body func(in io.Reader, out io.Writer) int, options ...Option) {
	check := run.NewGoCheck(name)
	g.declare(check, apply(options, &check.Fix, nil))
	g.funcs[check.Dir] = body
}

// Group declares a group called name, and calls body to collect its rows. Its
// rows run on this machine; GroupCommand declares a group that runs on another.
func (g *Group) Group(name string, body func(*Group) error) {
	group := run.NewGroup(name, "")
	g.add(group)
	if group.Dir != "" {
		g.err = errors.Join(g.err, body(&Group{dir: group.Dir, collection: g.collection}))
	}
}

// GroupCommand declares a group called name, whose rows a script that command
// runs declares, as preflight group NAME COMMAND does.
func (g *Group) GroupCommand(name, command string, options ...Option) {
	group := run.NewGroup(name, command)
	code, err := 0, apply(options, nil, &group.Remote)
	if err == nil {
		code, err = collect.Group(g.dir, group, command, g.stop)
	}
	if code != 0 && err == nil {
		err = fmt.Errorf("%s: %s exited %d", name, command, code)
	}
	g.err = errors.Join(g.err, err)
}

// Skip declares a row called name that this machine cannot run, and why.
func (g *Group) Skip(name, reason string) {
	g.add(run.NewSkip(name, reason))
}
