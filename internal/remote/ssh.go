// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package remote

import (
	"fmt"
	"os"
	"os/exec"
	"slices"

	"github.com/thehale/preflight/internal/process"
)

type mode struct {
	options []string
	input   bool
}

var (
	detached = mode{options: []string{"-n"}}
	relayed  = mode{options: []string{"-t", "-o", "LogLevel=ERROR"}, input: true}
)

func (c Checkout) ssh(script string, how mode) *exec.Cmd {
	options := slices.Concat(how.options, c.port(), c.timeouts())
	shell := exec.Command("ssh", append(options, "--", c.Host, script)...)
	if how.input {
		shell.Stdin = os.Stdin
	}
	return shell
}

func (c Checkout) port() []string {
	if c.Port == "" {
		return nil
	} else {
		return []string{"-p", c.Port}
	}
}

func execute(command *exec.Cmd, stop *process.Stop) error {
	if err := stop.Start(command); err == nil {
		return command.Wait()
	} else {
		return err
	}
}

func explain(err error, context string) error {
	if err == nil {
		return nil
	} else {
		return fmt.Errorf("%s: %w", context, err)
	}
}
