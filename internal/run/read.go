// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func Read(session string) (Rows, error) {
	depth, err := depthOf(session)
	rows := Rows{}

	for _, dir := range rowDirs(session) {
		row, loadErr := loadRow(dir, depth)
		rows, err = append(rows, row), errors.Join(err, loadErr)
	}
	return rows, err
}

func depthOf(session string) (int, error) {
	joined, err := Of(session)
	if err == nil {
		return joined.Depth + levels(joined.Dir, session), nil
	} else {
		return 0, err
	}
}

func levels(top, dir string) int {
	if dir == top {
		return 0
	} else {
		return 1 + levels(top, filepath.Dir(dir))
	}
}

func rowDirs(session string) []string {
	entries, _ := os.ReadDir(session)
	dirs := []string{}

	for _, entry := range entries {
		if entry.IsDir() && number(entry.Name()) > 0 {
			dirs = append(dirs, filepath.Join(session, entry.Name()))
		}
	}
	return slices.SortedFunc(slices.Values(dirs), numerically)
}

func number(name string) int {
	prefix, _, _ := strings.Cut(name, "-")
	n, _ := strconv.Atoi(prefix)
	return n
}

func numerically(a, b string) int {
	return number(filepath.Base(a)) - number(filepath.Base(b))
}

func loadRow(dir string, depth int) (Row, error) {
	stored := stored{Entry: Entry{Dir: dir, Depth: depth}}
	if err := load(filepath.Join(dir, record), &stored); err == nil {
		return stored.row()
	} else {
		return &Check{Entry: stored.Entry}, err
	}
}
