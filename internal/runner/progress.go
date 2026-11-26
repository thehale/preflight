// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package runner

import (
	"fmt"
	"strings"
	"time"

	"github.com/thehale/preflight/internal/run"
)

func progress(jobs []*job, waited *job) string {
	parts := []string{waited.elapsed(), count(jobs).String()}
	if running := running(jobs, waited); len(running) > 0 {
		parts = append(parts, "running: "+strings.Join(running, ", "))
	}
	return strings.Join(parts, " · ")
}

func (j *job) elapsed() string {
	if over(j.begun) {
		return fmt.Sprintf("%ds", int(time.Since(j.started).Seconds()))
	} else {
		return "0s"
	}
}

type tally struct {
	total, done, failed int
}

func count(jobs []*job) tally {
	counted := tally{}
	for _, job := range jobs {
		if job.runs() {
			counted.total++
			counted.add(job)
		}
	}
	return counted
}

func (t *tally) add(job *job) {
	if over(job.done) {
		t.done++
	}
	if over(job.done) && job.row.Status() == run.Failed {
		t.failed++
	}
}

func (t tally) String() string {
	if t.failed > 0 {
		return fmt.Sprintf("%d of %d done, %d failed", t.done, t.total, t.failed)
	} else {
		return fmt.Sprintf("%d of %d done", t.done, t.total)
	}
}

func running(jobs []*job, waited *job) []string {
	titles := []string{}
	for _, job := range jobs {
		if job != waited && job.runs() && over(job.begun) && !over(job.done) {
			titles = append(titles, job.row.Base().Title())
		}
	}
	return titles
}

func over(event chan struct{}) bool {
	select {
	case <-event:
		return true
	default:
		return false
	}
}
