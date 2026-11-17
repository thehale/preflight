// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package flags

import (
	"fmt"
	"slices"
	"strings"
)

func Option(args []string, flag string) (string, []string, error) {
	at := slices.IndexFunc(args, func(arg string) bool { return arg == flag || strings.HasPrefix(arg, flag+"=") })
	switch {
	case at < 0:
		return "", args, nil
	case args[at] != flag:
		return strings.TrimPrefix(args[at], flag+"="), slices.Delete(slices.Clone(args), at, at+1), nil
	case at+1 < len(args):
		return args[at+1], slices.Delete(slices.Clone(args), at, at+2), nil
	default:
		return "", args, fmt.Errorf("%s needs a value", flag)
	}
}

func Toggle(args []string, flag string) (bool, []string) {
	kept := slices.DeleteFunc(slices.Clone(args), func(arg string) bool { return arg == flag })
	return len(kept) < len(args), kept
}
