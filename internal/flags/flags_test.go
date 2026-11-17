// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package flags_test

import (
	"slices"
	"testing"

	"github.com/thehale/preflight/internal/flags"
)

func TestOption(t *testing.T) {
	cases := []struct {
		name       string
		args       []string
		value      string
		rest       []string
		needsValue bool
	}{
		{"absent", []string{"a"}, "", []string{"a"}, false},
		{"a separate value", []string{"a", "--remote", "mac", "b"}, "mac", []string{"a", "b"}, false},
		{"a joined value", []string{"a", "--remote=mac", "b"}, "mac", []string{"a", "b"}, false},
		{"an empty joined value", []string{"--remote="}, "", []string{}, false},
		{"a longer flag of the same start", []string{"--remote-setup", "x"}, "", []string{"--remote-setup", "x"}, false},
		{"no value", []string{"a", "--remote"}, "", []string{"a", "--remote"}, true},
	}

	for _, c := range cases {
		value, rest, err := flags.Option(c.args, "--remote")
		if value != c.value || !slices.Equal(rest, c.rest) || (err != nil) != c.needsValue {
			t.Errorf("%s: Option = %q, %q, %v", c.name, value, rest, err)
		}
	}
}
