// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run

import "slices"

func Settings(title string, args []string) Run {
	return Run{
		Title:            title,
		Fix:              slices.Contains(args, "--fix"),
		SkipsAreFailures: slices.Contains(args, "--skips-are-failures"),
		Verbose:          slices.Contains(args, "--verbose"),
	}
}
