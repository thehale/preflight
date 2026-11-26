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

func Read(root string) (Rows, error) {
	settings, err := Of(root)
	rows, readErr := read(root, 0, settings.Within)
	return rows, errors.Join(err, readErr)
}

func read(group string, depth int, path []string) (Rows, error) {
	rows := Rows{}
	var err error

	for _, dir := range rowDirs(group) {
		row, loadErr := loadRow(dir, depth, path)
		rows, err = append(rows, row), errors.Join(err, loadErr)
	}
	return rows, err
}

func rowDirs(group string) []string {
	entries, _ := os.ReadDir(group)
	dirs := []string{}

	for _, entry := range entries {
		if entry.IsDir() && number(entry.Name()) > 0 {
			dirs = append(dirs, filepath.Join(group, entry.Name()))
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

func loadRow(dir string, depth int, path []string) (Row, error) {
	stored := stored{Entry: Entry{Dir: dir, Depth: depth}}
	err := load(filepath.Join(dir, record), &stored)
	stored.Path = append(slices.Clone(path), stored.Name)

	if err == nil {
		return stored.row()
	} else {
		return &Check{Entry: stored.Entry}, err
	}
}
