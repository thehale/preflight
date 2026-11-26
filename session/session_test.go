// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package session_test

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/thehale/preflight/internal/terminal"
	"github.com/thehale/preflight/session"
)

func TestGoChecksNestUnderAGoGroup(t *testing.T) {
	isolate(t)
	code := 0

	summary := printed(func() {
		code = session.Run(nil, func(ci *session.Group) error {
			ci.Group("Go", func(group *session.Group) error {
				group.CheckFunc("Vet", func(_ io.Reader, out io.Writer) int { _, _ = fmt.Fprintln(out, "vetted"); return 0 })
				group.Skip("Race", "Needs cgo.")
				return nil
			})
			ci.CheckFunc("Fails", func(io.Reader, io.Writer) int { return 3 })
			return nil
		})
	})

	expect(t, summary, "==> Go: Vet", "vetted", "PASS 0 Go ", "PASS 0   Vet ", "SKIP -   Race Needs cgo. (-)", "FAIL 3 Fails ")
	if code != 1 {
		t.Errorf("Run = %d, want 1", code)
	}
}

func isolate(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("PREFLIGHT_GROUP", "")
}

func printed(during func()) string {
	reader, writer, _ := os.Pipe()
	stdout := make(chan []byte)
	go func() {
		read, _ := io.ReadAll(reader)
		stdout <- read
	}()
	redirect(writer, during)
	return terminal.Plain(string(<-stdout))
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

func TestAShellCheckRunsWithTheFixCommandUnderFix(t *testing.T) {
	isolate(t)

	summary := printed(func() {
		session.Run([]string{"--fix"}, func(ci *session.Group) error {
			ci.Check("Format", "echo checking", session.Fix("echo fixing"))
			ci.Check("Lint", "echo linting")
			return nil
		})
	})

	expect(t, summary, "fixing", "PASS 0 Format echo fixing ")
	if strings.Contains(summary, "Lint") || strings.Contains(summary, "checking") {
		t.Errorf("a fix run ran a check, or one without a fix:\n%s", summary)
	}
}

func TestAGoCheckRunsItsFixCommandUnderFix(t *testing.T) {
	isolate(t)

	summary := printed(func() {
		session.Run([]string{"--fix"}, func(ci *session.Group) error {
			ci.CheckFunc("Format", func(_ io.Reader, out io.Writer) int { _, _ = fmt.Fprintln(out, "checking"); return 1 }, session.Fix("echo fixing"))
			return nil
		})
	})

	expect(t, summary, "fixing", "PASS 0 Format echo fixing ")
	if strings.Contains(summary, "checking") {
		t.Errorf("a fix run called the Go check:\n%s", summary)
	}
}

func TestAGoCheckFixerRunsWithTheEnvironmentAndPipefail(t *testing.T) {
	isolate(t)
	t.Setenv("FOO", "bar")
	code := 0

	summary := printed(func() {
		code = session.Run([]string{"--fix"}, func(ci *session.Group) error {
			ci.CheckFunc("Format", func(io.Reader, io.Writer) int { return 0 }, session.Fix(`echo "FOO=${FOO-unset}"; false | true`))
			return nil
		})
	})

	if code != 1 || !strings.Contains(summary, "FOO=bar") || !strings.Contains(summary, "FAIL 1 Format") {
		t.Errorf("Run = %d with:\n%s\nwant the fixer to see FOO and fail its pipeline", code, summary)
	}
}

func TestAnErrorFromTheBodyFailsTheRunBeforeAnyCheck(t *testing.T) {
	isolate(t)
	code := 0

	summary := printed(func() {
		code = session.Run(nil, func(ci *session.Group) error {
			ci.Check("Never", "echo ran")
			return errors.New("broken")
		})
	})

	if code != 1 || strings.Contains(summary, "ran") {
		t.Errorf("Run = %d with:\n%s\nwant 1 and no check run", code, summary)
	}
}
