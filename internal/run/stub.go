// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run

import (
	"crypto/rand"
	"encoding/json"
	"strings"
	"time"
)

type Stub struct {
	ID      string
	Run     Run
	Command string
}

func NewStub(near Run, group *Group, columns int, color bool) Stub {
	far := near
	far.Title, far.Within, far.Started, far.Columns, far.Color = "", group.Path, time.Now(), columns, color
	return Stub{ID: strings.ToLower(rand.Text()), Run: far, Command: group.Detail}
}

func (s Stub) Settings() (string, string) {
	encoded, _ := json.Marshal(s.Run)
	return settings, string(encoded)
}
