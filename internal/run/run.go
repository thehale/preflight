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
	Title            string    `json:"title,omitempty"`
	Fix              bool      `json:"fix,omitempty"`
	SkipsAreFailures bool      `json:"skipsAreFailures"`
	Verbose          bool      `json:"verbose"`
	Started          time.Time `json:"started"`
	Within           []string  `json:"within,omitempty"`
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

func Of(dir string) (Run, error) {
	var run Run
	root, err := root(dir)
	if err == nil {
		run.Dir = root
		return run, load(filepath.Join(root, settings), &run)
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
