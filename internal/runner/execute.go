// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package runner

import (
	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/remote"
	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/terminal"
)

func execute(root string, funcs Funcs, stop *process.Stop) run.Rows {
	settings, _ := run.Of(root)
	drive(plan(read(root, settings.Fix)), batch{settings: settings, funcs: funcs, stop: stop, far: &remote.Visits{}})
	rows := read(root, settings.Fix)
	settle(rows)
	return rows
}

func drive(jobs []*job, batch batch) {
	start(jobs, batch)
	show(jobs, terminal.Of(batch.settings.Dir), batch.stop)
	batch.far.Leave()
}

func read(root string, fix bool) run.Rows {
	rows, err := run.Read(root)
	process.Complain(err)
	if fix {
		return fixers(rows)
	} else {
		return rows
	}
}

func fixers(rows run.Rows) run.Rows {
	chosen := run.Rows{}
	for _, row := range rows {
		if fixer := fixer(row); fixer != nil {
			chosen = append(chosen, fixer)
		}
	}
	return chosen
}

func fixer(row run.Row) run.Row {
	switch row := row.(type) {
	case *run.Check:
		return checkFixer(row)
	case *run.GoCheck:
		return checkFixer(&row.Check)
	case *run.Group:
		return groupFixer(row)
	default:
		return nil
	}
}

func checkFixer(check *run.Check) run.Row {
	if check.Fix == "" {
		return nil
	} else {
		fixer := *check
		fixer.Detail = check.Fix
		return &fixer
	}
}

func groupFixer(group *run.Group) run.Row {
	fixer := *group
	fixer.Rows = fixers(group.Rows)

	if len(fixer.Rows) == 0 && group.Destination == "" {
		return nil
	} else {
		return &fixer
	}
}

func plan(rows run.Rows) []*job {
	jobs := []*job{}
	for _, row := range rows {
		if group, isGroup := row.(*run.Group); isGroup && group.Destination == "" {
			jobs = append(jobs, plan(group.Rows)...)
		} else {
			jobs = append(jobs, newJob(row))
		}
	}
	return jobs
}

func start(jobs []*job, batch batch) {
	if batch.settings.Fix {
		go func() {
			for _, job := range jobs {
				job.run(batch)
			}
		}()
	} else {
		for _, job := range jobs {
			go job.run(batch)
		}
	}
}
