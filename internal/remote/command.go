// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package remote

import (
	"os/exec"

	"github.com/thehale/preflight/internal/process"
)

const mise = `export PATH="$HOME/.local/bin:$PATH"`

func (c Checkout) runScript(command string) string {
	return mise + "; cd " + c.quoted() + " && export PREFLIGHT_REMOTE=0 && exec bash -o pipefail -c " + process.Quote(command)
}

func (c Checkout) Check(command string) *exec.Cmd {
	return c.ssh(c.runScript(command), detached)
}

func (c Checkout) Relay(command string) *exec.Cmd {
	return c.ssh(c.runScript(command), relayed)
}
