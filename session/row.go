// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package session

import (
	"io"

	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/transcript"
)

// A Row is a check or group opened by hand, for a command its caller runs its
// own way.
type Row struct {
	session *Session
	row     run.Row
}

// Begin opens the row in its session and prints its heading.
func (r *Row) Begin() error {
	return r.session.Begin(r)
}

// Watch records printed as the open row's output, with a spinner when the
// session is live.
func (r *Row) Watch(printed io.Reader) error {
	stop := process.Listen()
	defer stop.Rethrow()
	return transcript.Capture(r.session.dir, printed)
}

// End closes the open row with its command's exit code.
func (r *Row) End(code int) error {
	return transcript.End(r.session.dir, code)
}
