// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

// Package machine names the machines a session runs its checks on, and runs a
// command on one outside any session.
//
// A Machine is either this one, or a far one reached over ssh, with a checkout
// there that preflight pushes the current branch to. Named looks a far machine
// up in the environment, and is this one where nothing names it:
//
//	mac := machine.Named("macos", "bin/setup macos") // from PREFLIGHT_REMOTE_MACOS
//	code := mac.Exec("bin/macos/dev", "--watch")
package machine
