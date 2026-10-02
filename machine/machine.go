// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package machine

import (
	"os"
	"regexp"
	"strings"

	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/remote"
	"github.com/thehale/preflight/internal/terminal"
)

// A Machine is where a session's checks run: this machine, or a far one
// reached over ssh with the command that sets it up.
type Machine struct {
	destination, setup string
}

// Named is the machine whose destination PREFLIGHT_REMOTE_NAME holds, or name
// itself when it is a destination such as host:path, set up by setup. It is
// this machine when nothing names it, or when PREFLIGHT_REMOTE is 0.
func Named(name, setup string) Machine {
	if os.Getenv("PREFLIGHT_REMOTE") == "0" {
		return Local()
	} else if isAddress(name) {
		return Machine{destination: name, setup: setup}
	} else {
		return Machine{destination: strings.TrimSpace(os.Getenv(Variable(name))), setup: setup}
	}
}

// Local is this machine.
func Local() Machine {
	return Machine{}
}

func isAddress(name string) bool {
	return strings.ContainsAny(name, ":@")
}

var unsafe = regexp.MustCompile(`[^A-Z0-9]+`)

// Variable is the environment variable that names the machine called name.
func Variable(name string) string {
	return "PREFLIGHT_REMOTE_" + unsafe.ReplaceAllString(strings.ToUpper(name), "_")
}

// Destination is the far machine's host:path or ssh:// URL, or "" for this
// machine.
func (m Machine) Destination() string {
	return m.destination
}

// Setup is the command that prepares the far machine.
func (m Machine) Setup() string {
	return m.setup
}

// Exec runs words as one command on the machine, with its input, output and
// exit code passed straight through. It returns 125 when the command never
// ran, because the machine's address is malformed, or the machine could not be
// reached, delivered to or set up.
func (m Machine) Exec(words ...string) int {
	stop := process.Listen()
	defer stop.Rethrow()
	command := process.Quote(words...)

	if m.destination == "" {
		return process.Run(process.Bash(command), stop)
	} else {
		return m.relay(command, stop)
	}
}

func (m Machine) relay(command string, stop *process.Stop) int {
	create := func() (*os.File, error) { return os.CreateTemp("", "preflight-setup-*.log") }
	setup := remote.Setup{Command: m.setup, Log: create, Display: terminal.Here()}
	return remote.Run(m.destination, setup, stop, func(far remote.Checkout) int { return process.Run(far.Relay(command), stop) })
}
