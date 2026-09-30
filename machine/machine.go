// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package machine

import (
	"os"
	"regexp"
	"strings"
)

type Machine struct {
	destination, setup string
}

func Named(name, setup string) Machine {
	if os.Getenv("PREFLIGHT_REMOTE") == "0" {
		return Local()
	} else if isAddress(name) {
		return Machine{destination: name, setup: setup}
	} else {
		return Machine{destination: strings.TrimSpace(os.Getenv(Variable(name))), setup: setup}
	}
}

func Local() Machine {
	return Machine{}
}

func isAddress(name string) bool {
	return strings.ContainsAny(name, ":@")
}

var unsafe = regexp.MustCompile(`[^A-Z0-9]+`)

func Variable(name string) string {
	return "PREFLIGHT_REMOTE_" + unsafe.ReplaceAllString(strings.ToUpper(name), "_")
}

func (m Machine) Destination() string {
	return m.destination
}

func (m Machine) Setup() string {
	return m.setup
}
