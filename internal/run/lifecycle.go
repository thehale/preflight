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
	"time"
)

func Begin(session string, row Row) error {
	depth, err := depthOf(session)
	if err == nil {
		err = hold(session)
	}
	if err == nil {
		place(session, row.Base(), depth)
		return create(row)
	} else {
		return err
	}
}

func hold(session string) error {
	err := os.Mkdir(filepath.Join(session, running), 0o700)
	if errors.Is(err, fs.ErrExist) {
		return errors.New("a check is still running in " + session + ", and a script runs one at a time")
	} else {
		return err
	}
}

const running = "running"

func place(session string, row *Entry, depth int) {
	dirname := fmt.Sprintf("%03d-%s", len(rowDirs(session))+1, slug(row.Name))
	row.Dir, row.Depth, row.Started = filepath.Join(session, dirname), depth, time.Now()
}

var unsafe = regexp.MustCompile(`[^a-z0-9]+`)

func slug(name string) string {
	return strings.Trim(unsafe.ReplaceAllString(strings.ToLower(name), "-"), "-")
}

func create(row Row) error {
	if err := os.Mkdir(row.Base().Dir, 0o700); err == nil {
		return save(filepath.Join(row.Base().Dir, record), row.stored())
	} else {
		return err
	}
}

func End(session string, code int) (Row, error) {
	row, err := Open(session)
	if err == nil {
		base := row.Base()
		base.Result = &Result{Code: code, Took: time.Since(base.Started)}
		saveErr := save(filepath.Join(base.Dir, record), row.stored())
		return row, errors.Join(saveErr, os.Remove(filepath.Join(session, running)))
	} else {
		return row, err
	}
}

func Open(session string) (Row, error) {
	rows, err := Read(session)
	if err == nil && len(rows) > 0 && rows[len(rows)-1].Base().Result == nil {
		return rows[len(rows)-1], nil
	} else {
		return nil, errors.Join(err, errors.New("nothing is running in "+session))
	}
}
