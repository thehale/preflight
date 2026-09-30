// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run

const record = "row.json"

type stored struct {
	Kind string `json:"kind"`
	Entry
	Token string `json:"token,omitempty"`
}

func (c *Check) stored() stored {
	return stored{Kind: "check", Entry: c.Entry}
}

func (g *Group) stored() stored {
	return stored{Kind: "group", Entry: g.Entry, Token: g.Token}
}

func (s *Skip) stored() stored {
	return stored{Kind: "skip", Entry: s.Entry}
}

func (s stored) row() (Row, error) {
	switch s.Kind {
	case "group":
		rows, err := Read(s.Dir)
		return &Group{Entry: s.Entry, Token: s.Token, Rows: rows}, err
	case "skip":
		return &Skip{Entry: s.Entry}, nil
	default:
		return &Check{Entry: s.Entry}, nil
	}
}
