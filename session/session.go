// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package session

import (
	"crypto/rand"
	"errors"
	"io"
	"strings"

	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/shim"
	"github.com/thehale/preflight/internal/transcript"
	"github.com/thehale/preflight/machine"
)

type Session struct {
	dir   string
	place place
}

func Open(env []string, options Options) (*Session, error) {
	settings := run.Run{Name: options.Name, SkipsAreFailures: options.SkipsAreFailures, Verbose: options.Verbose}
	dir, err := run.Join(variable(env, "PREFLIGHT_SESSION"), variable(env, "PREFLIGHT_GROUP"), settings)
	return &Session{dir: dir, place: here{}}, err
}

func variable(env []string, name string) string {
	found := ""
	for _, entry := range env {
		if setting, named := strings.CutPrefix(entry, name+"="); named {
			found = setting
		}
	}
	return found
}

func Current(env []string) (*Session, error) {
	if dir := variable(env, "PREFLIGHT_SESSION"); dir == "" {
		return nil, errors.New("not in a preflight session, so start one with preflight init")
	} else {
		return &Session{dir: dir, place: here{}}, nil
	}
}

func (s *Session) Dir() string {
	return s.dir
}

func (s *Session) Shim(args []string) string {
	return shim.For(s.dir, args)
}

func (s *Session) On(m machine.Machine) *Session {
	if m.Destination() == "" {
		return s
	} else {
		return &Session{dir: s.dir, place: there{m}}
	}
}

func (s *Session) Check(name, command string) error {
	check := run.NewCheck(name, command)
	return s.run(check, func(stop *process.Stop) int { return s.place.check(s, check, stop) })
}

func (s *Session) run(row run.Row, runs func(stop *process.Stop) int) error {
	if err := transcript.Begin(s.dir, row); err == nil {
		stop := process.Listen()
		defer stop.Rethrow()
		return transcript.End(s.dir, runs(stop))
	} else {
		return err
	}
}

func (s *Session) CheckFunc(name string, body func(out io.Writer) int) error {
	return s.run(run.NewCheck(name, ""), func(*process.Stop) int {
		return transcript.RunFunc(s.dir, body)
	})
}

func (s *Session) NewCheck(name, command string) *Row {
	return &Row{session: s, row: run.NewCheck(name, command)}
}

func (s *Session) Group(name, command string) error {
	group := run.NewGroup(name, command, rand.Text())
	return s.run(group, func(stop *process.Stop) int { return s.place.group(s, group, stop) })
}

func (s *Session) GroupFunc(name string, body func(group *Session)) error {
	group := run.NewGroup(name, "", "")
	return s.run(group, func(*process.Stop) int {
		body(&Session{dir: group.Dir, place: s.place})
		return 0
	})
}

func (s *Session) NewGroup(name, command, token string) *Row {
	return &Row{session: s, row: run.NewGroup(name, command, token)}
}

func (s *Session) Begin(row *Row) error {
	if row.row == nil || row.row.Base().Dir != "" {
		return errors.New("this row has already begun")
	} else {
		return transcript.Begin(s.dir, row.row)
	}
}

func (s *Session) ActiveRow() *Row {
	return &Row{session: s}
}

func (s *Session) Skip(name, reason string) error {
	return transcript.Skip(s.dir, run.NewSkip(name, reason))
}

func (s *Session) Finish(code int) int {
	finished, err := run.Of(s.dir)
	rows, readErr := run.Read(s.dir)

	if err := errors.Join(err, readErr); err != nil {
		process.Complain(err)
		return 2
	} else if finished.Dir == s.dir {
		return summarize(finished, rows, code)
	} else {
		return exit(rows, code)
	}
}
