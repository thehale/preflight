// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package report_test

import (
	"testing"

	"github.com/thehale/preflight/internal/report"
)

func TestFittedNoteCountsRunes(t *testing.T) {
	fitted := colors.ReplaceAllString(report.FittedNote(0, 5, "⠋ héllo"), "")
	if fitted != "⠋ hé" {
		t.Errorf("FittedNote = %q, want %q", fitted, "⠋ hé")
	}
}
