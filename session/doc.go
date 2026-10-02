// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

// Package session runs a project's checks and reports how they went, as
// preflight's command line does.
//
// A Session records a row for each check, group and skip it runs, and Finish
// prints their summary and returns the run's exit code. A group nests the rows
// of another script, or of a Go function, under its own:
//
//	options, _ := session.Settings(os.Args[1:])
//	s, err := session.Open(os.Environ(), options)
//
//	s.Check("Lint", "shellcheck bin/ci")
//	s.Group("Android", "bin/android/ci")
//	s.Skip("iOS: Build", "Needs a Mac.")
//	os.Exit(s.Finish(0))
//
// If you want to write checks in Go...
//
//	s.CheckFunc("Vet", func(out io.Writer) int { ... })
//	s.GroupFunc("Bash", func(bash *session.Session) { bash.Check("Lint", "shellcheck bin/ci") })
//
// If you want to run checks on another machine...
//
//	mac := machine.Named("macos", "bin/setup macos")
//	s.On(mac).Group("macOS", "bin/macos/ci")
//
// If you want to run a command your own way and record it as a row...
//
//	lint := s.NewCheck("Lint", "shellcheck bin/ci")
//	lint.Begin()
//	lint.Watch(output)
//	lint.End(code)
package session
