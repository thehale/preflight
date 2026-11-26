// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package run

type Status string

const (
	Passed  Status = "PASS"
	Failed  Status = "FAIL"
	Skipped Status = "SKIP"
	Stopped Status = "STOP"
)
