// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package session

import (
	"io"

	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/transcript"
)

type Row struct {
	session *Session
	row     run.Row
}

func (r *Row) Begin() error {
	return r.session.Begin(r)
}

func (r *Row) Watch(printed io.Reader) error {
	stop := process.Listen()
	defer stop.Rethrow()
	return transcript.Capture(r.session.dir, printed)
}

func (r *Row) End(code int) error {
	return transcript.End(r.session.dir, code)
}
