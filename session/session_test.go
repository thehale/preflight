// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package session_test

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/thehale/preflight/machine"
	"github.com/thehale/preflight/session"
)

func TestGoChecksNestUnderAGoGroup(t *testing.T) {
	s := opened(t)
	code := 0

	summary := printed(func() {
		_ = s.GroupFunc("Go", func(group *session.Session) {
			_ = group.CheckFunc("Vet", func(out io.Writer) int { _, _ = fmt.Fprintln(out, "vetted"); return 0 })
			_ = group.Skip("Race", "Needs cgo.")
		})
		_ = s.CheckFunc("Fails", func(io.Writer) int { return 3 })
		code = s.Finish(0)
	})

	expect(t, summary, "PASS 0 Go ", "PASS 0   Vet ", "SKIP -   Race Needs cgo. (-)", "FAIL 3 Fails ")
	if code != 1 {
		t.Errorf("Finish = %d, want 1", code)
	}
}

func opened(t *testing.T) *session.Session {
	t.Setenv("TMPDIR", t.TempDir())
	s, err := session.Open(nil, session.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

var colors = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func printed(during func()) string {
	reader, writer, _ := os.Pipe()
	redirect(writer, during)
	out, _ := io.ReadAll(reader)
	return colors.ReplaceAllString(string(out), "")
}

func redirect(writer *os.File, during func()) {
	stdout := os.Stdout
	os.Stdout = writer
	defer func() { os.Stdout, _ = stdout, writer.Close() }()
	during()
}

func expect(t *testing.T, summary string, lines ...string) {
	t.Helper()
	for _, line := range lines {
		if !strings.Contains(summary, line) {
			t.Errorf("output lacks %q:\n%s", line, summary)
		}
	}
}

func TestOnTheLocalMachineIsTheSameSession(t *testing.T) {
	s := opened(t)

	if s.On(machine.Local()) != s {
		t.Error("On(machine.Local()) made a second session, want the same one")
	}
}

func TestACheckOpenedByHandRecordsWhatItWatched(t *testing.T) {
	s := opened(t)

	summary := printed(func() {
		lint := s.NewCheck("Lint", "shellcheck bin/ci")
		_ = lint.Begin()
		_ = lint.Watch(strings.NewReader("clean\n"))
		_ = lint.End(4)
		s.Finish(0)
	})

	expect(t, summary, "clean\n", "FAIL 4 Lint shellcheck bin/ci ")
}

func TestBeginRefusesARowThatHasBegun(t *testing.T) {
	s := opened(t)
	lint := s.NewCheck("Lint", "shellcheck bin/ci")

	_ = lint.Begin()
	_ = lint.End(0)
	err := lint.Begin()

	if err == nil {
		t.Error("Begin on a row that has begun = nil, want an error")
	}
}

func TestBeginRefusesTheActiveRow(t *testing.T) {
	s := opened(t)

	_ = s.NewCheck("Lint", "shellcheck bin/ci").Begin()
	err := s.ActiveRow().Begin()

	if err == nil {
		t.Error("Begin on the active row = nil, want an error")
	}
}
