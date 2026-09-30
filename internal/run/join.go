// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run

import (
	"os"
	"path/filepath"
)

func Join(handed, token string, settings Run) (string, error) {
	if group, ok := claim(handed, token, settings.Name); ok {
		return group, nil
	} else {
		return Create(settings)
	}
}

func claim(handed, token, name string) (string, bool) {
	open, _ := Open(handed)
	group, isGroup := open.(*Group)
	joined, _ := Of(handed)
	claimable := isGroup && filepath.IsAbs(handed) && token != "" && token == group.Token && (name == "" || name == joined.Name)

	if claimable {
		return group.Dir, os.Mkdir(filepath.Join(group.Dir, "claimed"), 0o700) == nil
	} else {
		return "", false
	}
}
