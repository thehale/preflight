// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run

import "slices"

type Rows []Row

func (rows Rows) Any(status Status) bool {
	return slices.ContainsFunc(rows.Flat(), func(row Row) bool { return row.Status() == status })
}

func (rows Rows) Flat() Rows {
	flat := Rows{}
	for _, row := range rows {
		flat = append(append(flat, row), row.Children().Flat()...)
	}
	return flat
}

func (rows Rows) All(status Status) bool {
	return !slices.ContainsFunc(rows, func(row Row) bool { return row.Status() != status })
}
