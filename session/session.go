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

// A Session records the rows of a run, or of a group within one.
type Session struct {
	dir   string
	place place
}

// Open starts a session, or joins the group of a parent session that handed
// this process PREFLIGHT_SESSION and PREFLIGHT_GROUP in env.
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

// Current is the session PREFLIGHT_SESSION names in env, as preflight's
// commands find it from inside a script.
func Current(env []string) (*Session, error) {
	if dir := variable(env, "PREFLIGHT_SESSION"); dir == "" {
		return nil, errors.New("not in a preflight session, so start one with preflight init")
	} else {
		return &Session{dir: dir, place: here{}}, nil
	}
}

// Dir is where the session keeps its rows and each check's output.
func (s *Session) Dir() string {
	return s.dir
}

// Shim is the bash that eval "$(preflight init -- "$@")" runs. It joins the
// script to the session, hands the script args as its own, and defines check,
// group and skip.
func (s *Session) Shim(args []string) string {
	return shim.For(s.dir, args)
}

// On is the session with its checks and groups run on m, and their rows
// recorded here. On this machine, it is the session itself.
func (s *Session) On(m machine.Machine) *Session {
	if m.Destination() == "" {
		return s
	} else {
		return &Session{dir: s.dir, place: there{m}}
	}
}

// Check runs command in a fresh bash as a row called name, and records its
// output and exit code. A failing check does not stop the session, and the
// error is for a row that could not be recorded.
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

// CheckFunc runs body as a check called name, and records what it writes to
// out and the exit code it returns.
func (s *Session) CheckFunc(name string, body func(out io.Writer) int) error {
	return s.run(run.NewCheck(name, ""), func(*process.Stop) int {
		return transcript.RunFunc(s.dir, body)
	})
}

// NewCheck is a check called name, for command, to open with Begin.
func (s *Session) NewCheck(name, command string) *Row {
	return &Row{session: s, row: run.NewCheck(name, command)}
}

// Group runs command as a row called name. A preflight script that command
// starts joins the session, and its rows nest under the group.
func (s *Session) Group(name, command string) error {
	group := run.NewGroup(name, command, rand.Text())
	return s.run(group, func(stop *process.Stop) int { return s.place.group(s, group, stop) })
}

// GroupFunc runs body as a group called name, and the rows body runs on group
// nest under it.
func (s *Session) GroupFunc(name string, body func(group *Session)) error {
	group := run.NewGroup(name, "", "")
	return s.run(group, func(*process.Stop) int {
		body(&Session{dir: group.Dir, place: s.place})
		return 0
	})
}

// NewGroup is a group called name, for command, which a script started with
// PREFLIGHT_GROUP set to token joins.
func (s *Session) NewGroup(name, command, token string) *Row {
	return &Row{session: s, row: run.NewGroup(name, command, token)}
}

// Begin opens row in the session and prints its heading. A row begins once,
// so Begin refuses one already begun, or one ActiveRow gave.
func (s *Session) Begin(row *Row) error {
	if row.row == nil || row.row.Base().Dir != "" {
		return errors.New("this row has already begun")
	} else {
		return transcript.Begin(s.dir, row.row)
	}
}

// ActiveRow is the row open in the session. It can be watched and ended from
// a process other than the one that began it.
func (s *Session) ActiveRow() *Row {
	return &Row{session: s}
}

// Skip records a row called name that this machine cannot run, and why.
func (s *Session) Skip(name, reason string) error {
	return transcript.Skip(s.dir, run.NewSkip(name, reason))
}

// Finish ends the session with the exit code its caller stopped with, and
// returns the run's exit code. The top session prints the summary first.
func (s *Session) Finish(code int) int {
	finished, err := run.Of(s.dir)
	rows, readErr := run.Read(s.dir)

	if err := errors.Join(err, readErr); err != nil {
		process.Complain(err)
		return 1
	} else if finished.Dir == s.dir {
		return summarize(finished, rows, code)
	} else {
		return exit(rows, code)
	}
}
