// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package report

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/thehale/preflight/internal/run"
)

func Summary(finished run.Run, rows run.Rows) string {
	lines := []string{"", yellow(title(finished.Title)), ""}
	for _, row := range rows.Flat() {
		lines = append(lines, Line(row))
	}
	lines = append(lines, total(finished), "")
	lines = append(lines, Verdict(rows, finished.SkipsAreFailures), "")

	return strings.Join(lines, "\n")
}

func Kept(dir string) string {
	return "Each check's output is in " + dir + "\n"
}

func title(name string) string {
	if name == "" {
		return "==> Summary <=="
	} else {
		return "==> " + name + ": Summary <=="
	}
}

func Line(row run.Row) string {
	code, took := "-", "-"
	base := row.Base()
	if row.Ran() {
		code, took = strconv.Itoa(base.Result.Code), seconds(base.Result.Took)
	}
	named := strings.Join(append([]string{strings.Repeat("  ", base.Depth) + blue(base.Name)}, detail(base)...), " ")
	return fmt.Sprintf("%s %s %s (%s)", outcome(row.Status()), code, named, took)
}

func detail(entry *run.Entry) []string {
	if entry.Detail == "" {
		return nil
	} else {
		return []string{grey(strings.ReplaceAll(entry.Detail, "\n", " "))}
	}
}

func seconds(took time.Duration) string {
	hundredths := took.Milliseconds() / 10
	return fmt.Sprintf("%d.%02ds", hundredths/100, hundredths%100)
}

func outcome(status run.Status) string {
	switch status {
	case run.Passed:
		return green(string(status))
	case run.Failed, run.Stopped:
		return red(string(status))
	default:
		return yellow(string(status))
	}
}

func total(finished run.Run) string {
	return fmt.Sprintf("%s (%s)", yellow("TOTAL"), seconds(time.Since(finished.Started)))
}
