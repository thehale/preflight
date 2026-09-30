// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run_test

import (
	"testing"

	"github.com/thehale/preflight/internal/run"
)

func TestJoinStartsARunWhenHandedNothing(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	session := joined(t, "", run.Run{Verbose: true})

	settings, err := run.Of(session)
	if err != nil || settings.Dir != session || !settings.Verbose {
		t.Errorf("run.Of(%q) = %+v, %v; want a verbose run rooted there", session, settings, err)
	}
}

const token = "the group's token"

func joined(t *testing.T, handed string, settings run.Run) string {
	t.Helper()
	session, err := run.Join(handed, token, settings)
	if err != nil {
		t.Fatal(err)
	}
	return session
}

func TestJoinClaimsAnOpenGroupOnce(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	top := joined(t, "", run.Run{})
	group := begun(t, top, aGroup())

	if first := joined(t, top, run.Run{}); first != group.Dir {
		t.Errorf("first join = %q, want the group %q", first, group.Dir)
	}
	if second := joined(t, top, run.Run{}); second == group.Dir {
		t.Errorf("second join = %q, want a run of its own", second)
	}
}

func begun(t *testing.T, session string, row run.Row) *run.Entry {
	t.Helper()
	if err := run.Begin(session, row); err != nil {
		t.Fatal(err)
	}
	return row.Base()
}

func aGroup() run.Row {
	return run.NewGroup("A group", "", token)
}

func TestJoinLeavesAGroupWithAnotherToken(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	top := joined(t, "", run.Run{})
	group := begun(t, top, aGroup())

	session, err := run.Join(top, "a token from an earlier group", run.Run{})
	if err != nil || session == group.Dir {
		t.Errorf("join = %q, %v; want a run of its own", session, err)
	}
}

func TestJoinLeavesACheckAlone(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	top := joined(t, "", run.Run{})
	check := begun(t, top, aCheck())

	if session := joined(t, top, run.Run{}); session == check.Dir {
		t.Errorf("join = %q, want a run of its own rather than the check", session)
	}
}

func aCheck() run.Row {
	return run.NewCheck("A check", "")
}

func TestJoinLeavesARunOfAnotherName(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	top := joined(t, "", run.Run{Name: "ci"})
	group := begun(t, top, aGroup())

	if session := joined(t, top, run.Run{Name: "setup"}); session == group.Dir {
		t.Errorf("join named setup = %q, want a run of its own", session)
	}
}

func TestNestedRowsSitOneLevelDeeper(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	top := joined(t, "", run.Run{})
	group := begun(t, top, aGroup())
	inner := begun(t, joined(t, top, run.Run{}), aCheck())

	if group.Depth != 0 || inner.Depth != 1 {
		t.Errorf("depths = %d, %d; want 0, 1", group.Depth, inner.Depth)
	}
}

func TestBeginRefusesASecondRowWhileOneRuns(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	top := joined(t, "", run.Run{})
	begun(t, top, aCheck())

	if err := run.Begin(top, run.NewCheck("Overlapping", "")); err == nil {
		t.Error("run.Begin started a second row while the first was running")
	}
}

func TestEndClosesTheOpenRow(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	top := joined(t, "", run.Run{})
	begun(t, top, aCheck())

	ended, err := run.End(top, 3)
	if err != nil || ended.Base().Result == nil || ended.Base().Result.Code != 3 {
		t.Errorf("run.End = %+v, %v; want an ended row with code 3", ended, err)
	}
	if _, err := run.Open(top); err == nil {
		t.Error("run.Open found a row after it ended")
	}
}
