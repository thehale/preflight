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

func Summary(finished run.Run, rows run.Rows, code int) string {
	lines := []string{"", yellow("==> Summary <=="), ""}
	for _, row := range rows.Flat() {
		lines = append(lines, line(row))
	}
	lines = append(lines, total(finished), "")
	lines = append(lines, Verdict(rows, code, finished.SkipsAreFailures)...)
	lines = append(lines, "Each check's output is in "+finished.Dir, "")

	return strings.Join(lines, "\n")
}

func line(row run.Row) string {
	code, took := "-", "-"
	base := row.Base()
	if row.Ran() {
		code, took = strconv.Itoa(base.Result.Code), seconds(base.Result.Took)
	}
	detail := strings.ReplaceAll(base.Detail, "\n", " ")
	return fmt.Sprintf("%s %s %s%s %s (%s)", outcome(row.Status()), code, indent(base.Depth), blue(base.Name), grey(detail), took)
}

func seconds(took time.Duration) string {
	hundredths := took.Milliseconds() / 10
	return fmt.Sprintf("%d.%02ds", hundredths/100, hundredths%100)
}

func outcome(status run.Status) string {
	switch status {
	case run.Passed:
		return green(string(status))
	case run.Failed:
		return red(string(status))
	default:
		return yellow(string(status))
	}
}

func total(finished run.Run) string {
	return fmt.Sprintf("%s (%s)", yellow("TOTAL"), seconds(time.Since(finished.Started)))
}
