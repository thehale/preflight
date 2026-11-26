// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/thehale/preflight/internal/run"
)

func TestReadNamesEachRowByItsPathFromTheTop(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	root := created(t, run.Run{Within: []string{"macOS"}})
	group := run.NewGroup("Bash", "")
	added(t, root, group)
	added(t, group.Dir, run.NewCheck("Lint", "shellcheck bin/ci"))
	added(t, root, run.NewSkip("Later", "Needs a Mac."))

	rows, err := run.Read(root)
	if err != nil {
		t.Fatal(err)
	}
	lint := rows[0].Children()[0].Base()
	if !slices.Equal(lint.Path, []string{"macOS", "Bash", "Lint"}) || lint.Depth != 1 || len(rows) != 2 {
		t.Errorf("read %d rows, the check at %q and depth %d", len(rows), lint.Path, lint.Depth)
	}
}

func created(t *testing.T, settings run.Run) string {
	t.Helper()
	root, err := run.Create(settings)
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func added(t *testing.T, group string, row run.Row) {
	t.Helper()
	if err := run.Add(group, row); err != nil {
		t.Fatal(err)
	}
}

func TestAddNumbersRowsInTheOrderTheyArrive(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	root := created(t, run.Run{})
	first, second := run.NewCheck("Same name", ""), run.NewCheck("Same name", "")
	added(t, root, first)
	added(t, root, second)

	if filepath.Base(first.Dir) != "001-same-name" || filepath.Base(second.Dir) != "002-same-name" {
		t.Errorf("rows went to %q and %q", first.Dir, second.Dir)
	}
}
