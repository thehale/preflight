// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package collect

import (
	_ "embed"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/run"
)

const (
	Variable = "PREFLIGHT_GROUP"
	state    = "PREFLIGHT_STATE"
)

//go:embed prelude.bash
var functions string

func WritePrelude(root string) error {
	return os.WriteFile(run.StateOf(root), []byte(functions), 0o600)
}

func Bash(group string, args ...string) *exec.Cmd {
	return load(run.StateOf(group), append(Environ(), Variable+"="+group), args...)
}

func Current() string {
	return os.Getenv(Variable)
}

var withheld = []string{Variable, state, "PWD"}

func Environ() []string {
	return slices.DeleteFunc(os.Environ(), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return slices.Contains(withheld, name)
	})
}

func Replay(check *run.Check) *exec.Cmd {
	shell := load(check.State(), slices.Clone(check.Env), "-c", check.Detail)
	shell.Dir = check.Workdir
	return shell
}

func load(state string, env []string, args ...string) *exec.Cmd {
	shell := exec.Command("bash", append([]string{"--norc"}, args...)...)
	shell.Stdin = os.Stdin
	shell.Env = append(env, "BASH_ENV="+filepath.ToSlash(state))
	return shell
}

func Check(group string, row run.Shelled) error {
	check := row.Shell()
	workdir, err := os.Getwd()
	check.Workdir, check.Env = workdir, Environ()
	if err == nil {
		err = run.Add(group, row)
	}
	if err == nil {
		return keep(check.State(), "set -o pipefail\n")
	} else {
		return err
	}
}

func keep(replay string, after string) error {
	snapshot, err := consume()
	return errors.Join(err, os.WriteFile(replay, append(snapshot, after...), 0o600))
}

func consume() ([]byte, error) {
	if saved := os.Getenv(state); saved == "" {
		return nil, nil
	} else {
		snapshot, err := os.ReadFile(saved)
		return snapshot, errors.Join(err, os.Remove(saved))
	}
}

func Group(parent string, group *run.Group, body string, stop *process.Stop) (int, error) {
	settings, _ := run.Of(parent)
	prelude := ". " + process.Quote(filepath.ToSlash(run.StateOf(settings.Dir))) + "\n"
	if err := errors.Join(run.Add(parent, group), keep(group.State(), "set -e\n"+prelude)); err != nil {
		return 1, err
	} else if group.Destination == "" {
		return gather(group, body, stop), nil
	} else {
		return 0, nil
	}
}

func gather(group *run.Group, body string, stop *process.Stop) int {
	code := process.Run(Bash(group.Dir, "-c", body), stop)
	if code != 0 {
		group.Result = &run.Result{Code: code}
		process.Complain(run.Save(group))
	}
	return code
}
