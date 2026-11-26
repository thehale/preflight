// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package process

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestAnInterruptEndsEveryTreeStartedApart(t *testing.T) {
	stop := ListenApart()
	slow := []*exec.Cmd{exec.Command("bash", "-c", "sleep 10"), exec.Command("bash", "-c", "sleep 10 | cat")}
	for _, command := range slow {
		if err := stop.Start(command); err != nil {
			t.Fatal(err)
		}
	}

	started := time.Now()
	stop.handle(os.Interrupt)
	for _, command := range slow {
		_ = command.Wait()
	}

	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Errorf("the checks ran on for %s after the interrupt", elapsed)
	}
}
