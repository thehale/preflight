// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run

import (
	"path/filepath"
	"time"
)

type Row interface {
	Base() *Entry
	Heading() string
	Status() Status
	Ran() bool
	Children() Rows
	stored() stored
}

type Entry struct {
	Dir     string    `json:"-"`
	Depth   int       `json:"-"`
	Name    string    `json:"name"`
	Detail  string    `json:"detail"`
	Started time.Time `json:"started"`
	Result  *Result   `json:"result,omitempty"`
}

type Result struct {
	Code int           `json:"code"`
	Took time.Duration `json:"took"`
}

func (e *Entry) Base() *Entry {
	return e
}

func (e *Entry) Heading() string {
	return e.Detail
}

func (e *Entry) Ran() bool {
	return e.Result != nil
}

func (e *Entry) Children() Rows {
	return nil
}

func (e *Entry) Log() string {
	return filepath.Join(e.Dir, "log")
}

func (e *Entry) SetupLog() string {
	return filepath.Join(e.Dir, "setup.log")
}

type Check struct {
	Entry
}

func NewCheck(name, command string) *Check {
	return &Check{Entry: Entry{Name: name, Detail: command}}
}

func (c *Check) Status() Status {
	if c.broke() {
		return Failed
	} else {
		return Passed
	}
}

func (e *Entry) broke() bool {
	return e.Result == nil || e.Result.Code != 0
}

type Group struct {
	Entry
	Token string
	Rows  Rows
}

func NewGroup(name, command, token string) *Group {
	return &Group{Entry: Entry{Name: name, Detail: command}, Token: token}
}

func (g *Group) Status() Status {
	switch {
	case g.broke() || g.Rows.Any(Failed):
		return Failed
	case len(g.Rows) > 0 && g.Rows.All(Skipped):
		return Skipped
	default:
		return Passed
	}
}

func (g *Group) Children() Rows {
	return g.Rows
}

type Skip struct {
	Entry
}

func NewSkip(name, reason string) *Skip {
	return &Skip{Entry: Entry{Name: name, Detail: reason}}
}

func (*Skip) Status() Status {
	return Skipped
}

func (*Skip) Heading() string {
	return "skipped"
}

func (*Skip) Ran() bool {
	return false
}
