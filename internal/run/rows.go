// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run

import "slices"

type Rows []Row

func (rows Rows) Any(status Status) bool {
	return slices.ContainsFunc(rows, func(row Row) bool { return row.Status() == status })
}
