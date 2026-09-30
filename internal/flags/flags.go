// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package flags

import "slices"

func Toggle(args []string, flag string) (bool, []string) {
	kept := slices.DeleteFunc(slices.Clone(args), func(arg string) bool { return arg == flag })
	return len(kept) < len(args), kept
}
