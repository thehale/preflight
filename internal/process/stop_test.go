// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

//go:build !windows

package process_test

import (
	"os/exec"
	"testing"
	"time"

	"github.com/thehale/preflight/internal/process"
)

func TestRethrowWaitsOutTheGraceWhenOnlyTheChildWasSignalled(t *testing.T) {
	stop := signalledChild(t)

	started := time.Now()
	stop.Rethrow()
	elapsed := time.Since(started)

	if elapsed < 900*time.Millisecond {
		t.Errorf("Rethrow returned after %s, want it to wait out the grace period", elapsed)
	}
}

func signalledChild(t *testing.T) *process.Stop {
	stop := process.Listen()
	child := exec.Command("bash", "-c", "kill -INT $$")
	if err := stop.Start(child); err != nil {
		t.Fatal(err)
	}
	_ = child.Wait()
	return stop
}
