// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package shim_test

import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/thehale/preflight/internal/shim"
)

func TestForHandsTheScriptItsArgumentsIntact(t *testing.T) {
	args := []string{"--fix", "it's", "$HOME", "two words", "", "`date`"}
	script := strings.SplitN(shim.For("/tmp/run", args), "\n", 4)[2] + `; printf '%s\n' "$#" "$@"`

	out, err := exec.Command("bash", "-c", script).Output()
	got := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	want := append([]string{"6"}, args...)

	if err != nil || !slices.Equal(got, want) {
		t.Errorf("bash saw %q, %v; want %q", got, err, want)
	}
}
