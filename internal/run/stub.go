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
	ID    string
	Run   Run
	Group *Group
}

func NewStub(session string, group *Group, columns int, color bool) Stub {
	settings, _ := Of(session)
	settings.Depth, settings.Started, settings.Columns, settings.Color = group.Depth, time.Now(), columns, color

	return Stub{
		ID:    strings.ToLower(rand.Text()),
		Run:   settings,
		Group: NewGroup(group.Name, group.Detail, group.Token),
	}
}

const StubGroup = "001-far"

func (s Stub) Files() map[string]string {
	run, _ := json.Marshal(s.Run)
	group, _ := json.Marshal(s.Group.stored())
	return map[string]string{settings: string(run), StubGroup + "/" + record: string(group)}
}
