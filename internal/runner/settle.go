// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package runner

import (
	"cmp"
	"time"

	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/run"
)

func settle(rows run.Rows) {
	for _, row := range rows {
		if group, isGroup := row.(*run.Group); isGroup && group.Destination == "" {
			settle(group.Rows)
			group.Started, group.Result = span(group)
			process.Complain(run.Save(group))
		}
	}
}

func span(group *run.Group) (time.Time, *run.Result) {
	started, ended := time.Time{}, time.Time{}
	result := &run.Result{Code: collectCode(group)}

	for _, row := range group.Rows {
		if entry := row.Base(); row.Ran() {
			started, ended = earlier(started, entry.Started), later(ended, entry.Started.Add(entry.Result.Took))
			result.Code = cmp.Or(result.Code, entry.Result.Code)
			result.Stopped = result.Stopped || entry.Result.Stopped
		}
	}
	result.Took = ended.Sub(started)
	return started, result
}

func collectCode(group *run.Group) int {
	if group.Result == nil {
		return 0
	} else {
		return group.Result.Code
	}
}

func earlier(a, b time.Time) time.Time {
	if a.IsZero() || b.Before(a) {
		return b
	} else {
		return a
	}
}

func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	} else {
		return a
	}
}
