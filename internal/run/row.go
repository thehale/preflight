// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run

import (
	"path/filepath"
	"strings"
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
	Path    []string  `json:"-"`
	Name    string    `json:"name"`
	Detail  string    `json:"detail"`
	Started time.Time `json:"started"`
	Result  *Result   `json:"result,omitempty"`
}

type Result struct {
	Code    int           `json:"code"`
	Took    time.Duration `json:"took"`
	Stopped bool          `json:"stopped,omitempty"`
}

type Remote struct {
	Destination string `json:"destination,omitempty"`
	Setup       string `json:"setup,omitempty"`
}

type Machine interface {
	Destination() string
	Setup() string
}

func On(m Machine) Remote {
	return Remote{Destination: m.Destination(), Setup: m.Setup()}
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

func (e *Entry) Title() string {
	return strings.Join(e.Path, ": ")
}

func (e *Entry) Log() string {
	return filepath.Join(e.Dir, "log")
}

func (e *Entry) SetupLog() string {
	return filepath.Join(e.Dir, "setup.log")
}

func (e *Entry) State() string {
	return StateOf(e.Dir)
}

func StateOf(dir string) string {
	return filepath.Join(dir, "shell-state.bash")
}

func (e *Entry) Patch() string {
	return filepath.Join(e.Dir, "fixes.patch")
}

func (e *Entry) stopped() bool {
	return e.Result != nil && e.Result.Stopped
}

func (e *Entry) broke() bool {
	return e.Result == nil || (e.Result.Code != 0 && !e.Result.Stopped)
}

type Check struct {
	Entry
	Remote
	Fix     string
	Workdir string
	Env     []string
}

func NewCheck(name, command string) *Check {
	return &Check{Entry: Entry{Name: name, Detail: command}}
}

func (c *Check) Status() Status {
	switch {
	case c.stopped():
		return Stopped
	case c.broke():
		return Failed
	default:
		return Passed
	}
}

type Shelled interface {
	Row
	Shell() *Check
}

func (c *Check) Shell() *Check {
	return c
}

type GoCheck struct {
	Check
}

func NewGoCheck(name string) *GoCheck {
	return &GoCheck{Check: *NewCheck(name, "")}
}

type Group struct {
	Entry
	Remote
	Rows Rows
}

func NewGroup(name, command string) *Group {
	return &Group{Entry: Entry{Name: name, Detail: command}}
}

func (g *Group) Status() Status {
	switch {
	case g.broke() || g.Rows.Any(Failed):
		return Failed
	case g.stopped() || g.Rows.Any(Stopped):
		return Stopped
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
