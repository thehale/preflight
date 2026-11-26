// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func Add(group string, row Row) error {
	err := fs.ErrExist
	for number := len(rowDirs(group)) + 1; errors.Is(err, fs.ErrExist); number++ {
		row.Base().Dir = filepath.Join(group, fmt.Sprintf("%03d-%s", number, slug(row.Base().Name)))
		err = os.Mkdir(row.Base().Dir, 0o700)
	}
	if err == nil {
		return Save(row)
	} else {
		return err
	}
}

var unsafe = regexp.MustCompile(`[^a-z0-9]+`)

func slug(name string) string {
	return strings.Trim(unsafe.ReplaceAllString(strings.ToLower(name), "-"), "-")
}

func Save(row Row) error {
	return save(filepath.Join(row.Base().Dir, record), row.stored())
}
