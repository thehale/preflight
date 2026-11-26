// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package runner

import (
	"testing"
	"time"

	"github.com/thehale/preflight/internal/run"
)

func TestProgressCountsWhatIsDoneAndNamesWhatStillRuns(t *testing.T) {
	waited := started(named("Bash", "Test"), 3*time.Second)
	passed := finished(started(named("Lint"), 0), 0)
	failed := finished(started(named("Format"), 0), 1)
	remote := started(named("Remote", "Localhost"), 0)
	queued := newJob(named("Later"))
	skipped := finished(started(&run.Skip{}, 0), 0)

	shown := progress([]*job{waited, passed, failed, remote, queued, skipped}, waited)
	if want := "3s · 2 of 5 done, 1 failed · running: Remote: Localhost"; shown != want {
		t.Errorf("progress = %q, want %q", shown, want)
	}
}

func TestProgressLeavesOutFailuresAndRunningWhenThereAreNone(t *testing.T) {
	waited := newJob(named("Test"))
	passed := finished(started(named("Lint"), 0), 0)

	if shown, want := progress([]*job{passed, waited}, waited), "0s · 1 of 2 done"; shown != want {
		t.Errorf("progress = %q, want %q", shown, want)
	}
}

func named(path ...string) run.Row {
	return &run.Check{Entry: run.Entry{Path: path}}
}

func started(row run.Row, ago time.Duration) *job {
	job := newJob(row)
	job.started = time.Now().Add(-ago)
	close(job.begun)
	return job
}

func finished(job *job, code int) *job {
	job.row.Base().Result = &run.Result{Code: code}
	close(job.done)
	return job
}
