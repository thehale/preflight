// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run

const record = "row.json"

type stored struct {
	Kind string `json:"kind"`
	Entry
}

func (c *Check) stored() stored {
	return stored{Kind: "check", Entry: c.Entry}
}

func (s stored) row() (Row, error) {
	switch s.Kind {
	default:
		return &Check{Entry: s.Entry}, nil
	}
}
