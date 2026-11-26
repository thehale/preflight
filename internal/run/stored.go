// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run

const record = "row.json"

type stored struct {
	Kind string `json:"kind"`
	Entry
	Remote
	Fix     string   `json:"fix,omitempty"`
	Workdir string   `json:"workdir,omitempty"`
	Env     []string `json:"env,omitempty"`
}

func (c *Check) stored() stored {
	return stored{Kind: "check", Entry: c.Entry, Remote: c.Remote, Fix: c.Fix, Workdir: c.Workdir, Env: c.Env}
}

func (c *GoCheck) stored() stored {
	return stored{Kind: "go", Entry: c.Entry, Fix: c.Fix, Workdir: c.Workdir, Env: c.Env}
}

func (g *Group) stored() stored {
	return stored{Kind: "group", Entry: g.Entry, Remote: g.Remote}
}

func (s *Skip) stored() stored {
	return stored{Kind: "skip", Entry: s.Entry}
}

func (s stored) row() (Row, error) {
	switch s.Kind {
	case "group":
		rows, err := read(s.Dir, s.Depth+1, s.Path)
		return &Group{Entry: s.Entry, Remote: s.Remote, Rows: rows}, err
	case "skip":
		return &Skip{Entry: s.Entry}, nil
	case "go":
		return &GoCheck{Check: Check{Entry: s.Entry, Fix: s.Fix, Workdir: s.Workdir, Env: s.Env}}, nil
	default:
		return &Check{Entry: s.Entry, Remote: s.Remote, Fix: s.Fix, Workdir: s.Workdir, Env: s.Env}, nil
	}
}
