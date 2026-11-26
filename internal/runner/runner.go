// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package runner

import (
	"io"

	"github.com/thehale/preflight/internal/collect"
	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/report"
	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/terminal"
)

type Funcs map[string]func(in io.Reader, out io.Writer) int

func runTop(root string, gather Collect, funcs Funcs) int {
	settings, _ := run.Of(root)
	rows, code, stop := perform(root, gather, funcs)
	summarize(settings, rows)
	stop.Rethrow()

	if code != 0 || failed(rows) || (settings.SkipsAreFailures && rows.Any(run.Skipped)) {
		return 1
	} else {
		return 0
	}
}

func perform(root string, gather Collect, funcs Funcs) (run.Rows, int, *process.Stop) {
	collecting := process.Listen()
	code := gather(root, collecting)
	collecting.Rethrow()
	stop := listen(root)

	if code == 0 {
		return execute(root, funcs, stop), 0, stop
	} else {
		return run.Rows{collectFailure(root, code)}, code, stop
	}
}

func listen(root string) *process.Stop {
	if settings, _ := run.Of(root); settings.Fix {
		return process.ListenInTurn()
	} else {
		return process.ListenApart()
	}
}

func collectFailure(root string, code int) run.Row {
	settings, _ := run.Of(root)
	return &run.Check{Entry: run.Entry{Name: settings.Title, Started: settings.Started, Result: &run.Result{Code: code}}}
}

func summarize(settings run.Run, rows run.Rows) {
	if len(rows) > 0 {
		terminal.Of(settings.Dir).Print(report.Summary(settings, rows))
	}
}

func failed(rows run.Rows) bool {
	return rows.Any(run.Failed)
}

func Bare(check *run.Check) int {
	root, err := run.Create(run.Run{})
	if err == nil {
		err = collect.Check(root, check)
	}
	if err == nil {
		return runBare(root)
	} else {
		process.Complain(err)
		return 1
	}
}

func runBare(root string) int {
	stop := process.ListenInTurn()
	row := execute(root, nil, stop)[0]
	terminal.Of(root).Print("\n" + report.Line(row) + "\n")
	stop.Rethrow()
	return row.Base().Result.Code
}
