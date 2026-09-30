// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

//go:build !windows

package remote

import (
	"os"

	"golang.org/x/sys/unix"
)

func try(file *os.File) error {
	return unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB)
}
