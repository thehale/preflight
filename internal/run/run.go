// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type Run struct {
	Dir              string    `json:"-"`
	Name             string    `json:"name"`
	SkipsAreFailures bool      `json:"skipsAreFailures"`
	Verbose          bool      `json:"verbose"`
	Started          time.Time `json:"started"`
	Depth            int       `json:"depth,omitempty"`
	Columns          int       `json:"columns,omitempty"`
	Color            bool      `json:"color,omitempty"`
}

const settings = "run.json"

func Create(run Run) (string, error) {
	dir, err := os.MkdirTemp("", "preflight-")
	if err == nil {
		run.Started = time.Now()
		return dir, save(filepath.Join(dir, settings), run)
	} else {
		return "", err
	}
}

func save(path string, record any) error {
	encoded, _ := json.Marshal(record)
	staged := path + ".staged"

	if err := os.WriteFile(staged, encoded, 0o600); err == nil {
		return os.Rename(staged, path)
	} else {
		return err
	}
}

func Of(session string) (Run, error) {
	var run Run
	dir, err := root(session)
	if err == nil {
		run.Dir = dir
		return run, load(filepath.Join(dir, settings), &run)
	} else {
		return run, err
	}
}

func root(dir string) (string, error) {
	_, err := os.Stat(filepath.Join(dir, settings))
	parent := filepath.Dir(dir)

	if err == nil {
		return dir, nil
	} else if parent == dir || !errors.Is(err, os.ErrNotExist) {
		return "", errors.New("not part of a run: " + dir)
	} else {
		return root(parent)
	}
}

func load(path string, record any) error {
	encoded, err := os.ReadFile(path)
	if err == nil {
		return json.Unmarshal(encoded, record)
	} else {
		return err
	}
}
