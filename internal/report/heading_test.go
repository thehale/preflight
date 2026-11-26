// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package report_test

import (
	"strings"
	"testing"

	"github.com/thehale/preflight/internal/report"
	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/terminal"
)

func TestFittedNoteCountsRunes(t *testing.T) {
	fitted := terminal.Plain(report.FittedNote(5, "⠋ héllo"))
	if fitted != "⠋ hé" {
		t.Errorf("FittedNote = %q, want %q", fitted, "⠋ hé")
	}
}

func TestHeadingNamesACheckByItsWholePath(t *testing.T) {
	lint := &run.Check{Entry: run.Entry{Depth: 2, Path: []string{"Bash", "Nested", "Lint"}, Detail: "shellcheck bin/ci"}}

	heading := terminal.Plain(report.Heading(lint))
	if !strings.Contains(heading, "\n==> Bash: Nested: Lint shellcheck bin/ci\n") {
		t.Errorf("Heading = %q, want it flat and named by its path", heading)
	}
}
