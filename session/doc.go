// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

// Package session runs a project's checks and reports how they went, as
// preflight run does for a script.
//
// Run calls a function that declares the run's checks, groups and skips, then
// runs every check at once, prints each one whole in the order it was
// declared, and returns the run's exit code. A group only names and nests the
// rows declared inside it:
//
//	func main() {
//		os.Exit(session.Run(os.Args[1:], checks))
//	}
//
//	func checks(ci *session.Group) error {
//		ci.Group("Bash", func(bash *session.Group) error {
//			bash.Check("Lint", "git ls-files '*.sh' | xargs shellcheck")
//			bash.Check("Format", "git ls-files '*.sh' | xargs shfmt --diff",
//				session.Fix("git ls-files '*.sh' | xargs shfmt --write"))
//			return nil
//		})
//		ci.GroupCommand("Android", "bin/android/ci")
//		ci.Skip("iOS: Build", "Needs a Mac.")
//		return nil
//	}
//
// Given --fix, Run runs each check's fix command in place of the check, one at
// a time, and leaves out the checks that have none.
//
// If you want to write a check in Go...
//
//	ci.CheckFunc("Vet", func(in io.Reader, out io.Writer) int { ... })
//
// If you want to run checks on another machine...
//
//	mac := machine.Named("macos", "bin/setup macos")
//	ci.GroupCommand("macOS", "bin/macos/ci", session.On(mac))
package session
