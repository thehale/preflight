// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

//go:build !windows

package process

import (
	"os/exec"
	"testing"
	"time"
)

func TestRethrowWaitsOutTheGraceWhenOnlyTheChildWasSignalled(t *testing.T) {
	stop := signalledChild(t)
	stop.grace = 50 * time.Millisecond

	started := time.Now()
	stop.Rethrow()
	elapsed := time.Since(started)

	if elapsed < stop.grace {
		t.Errorf("Rethrow returned after %s, want it to wait out the grace period", elapsed)
	}
}

func signalledChild(t *testing.T) *Stop {
	stop := Listen()
	child := exec.Command("bash", "-c", "kill -INT $$")
	if err := stop.Start(child); err != nil {
		t.Fatal(err)
	}
	_ = child.Wait()
	return stop
}
