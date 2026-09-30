// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package process

import "strings"

func Quote(words ...string) string {
	quoted := []string{}
	for _, word := range words {
		quoted = append(quoted, "'"+strings.ReplaceAll(word, "'", `'\''`)+"'")
	}
	return strings.Join(quoted, " ")
}
