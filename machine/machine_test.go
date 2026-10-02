// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package machine_test

import (
	"testing"

	"github.com/thehale/preflight/machine"
)

func TestNamed(t *testing.T) {
	t.Setenv("PREFLIGHT_REMOTE", "1")
	t.Setenv("PREFLIGHT_REMOTE_MACOS", "you@mac:template-dev")
	t.Setenv("PREFLIGHT_REMOTE_WINDOWS", "  ")

	cases := []struct{ named, want string }{
		{"macos", "you@mac:template-dev"},
		{"windows", ""},
		{"ios", ""},
		{"you@mac:elsewhere", "you@mac:elsewhere"},
		{"ssh://you@mac/elsewhere", "ssh://you@mac/elsewhere"},
		{"localhost:/tmp/far", "localhost:/tmp/far"},
	}

	for _, c := range cases {
		if got := machine.Named(c.named, "").Destination(); got != c.want {
			t.Errorf("Named(%q) is at %q, want %q", c.named, got, c.want)
		}
	}
}

func TestVariableNamesTheMachineInCapitals(t *testing.T) {
	if got := machine.Variable("my-mac"); got != "PREFLIGHT_REMOTE_MY_MAC" {
		t.Errorf("Variable = %q", got)
	}
}

func TestNamedIsLocalWhenToldToStayLocal(t *testing.T) {
	t.Setenv("PREFLIGHT_REMOTE_MACOS", "you@mac:template-dev")
	t.Setenv("PREFLIGHT_REMOTE", "0")

	if got := machine.Named("macos", "").Destination(); got != "" {
		t.Errorf("Destination = %q on the far side, want here", got)
	}
}

func TestExecOnTheLocalMachineHandsBackTheExitCode(t *testing.T) {
	if code := machine.Local().Exec("bash", "-c", "exit 3"); code != 3 {
		t.Errorf("Exec = %d, want 3", code)
	}
}
