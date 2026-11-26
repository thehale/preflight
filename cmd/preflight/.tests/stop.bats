#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load helpers

@test "SIGTERM stops the run as Ctrl-C does" {
	write script 'check "Slow" "touch started; sleep 5; touch slow"'

	interrupt TERM started ./script
	sleep 5

	[ "$code" -eq 143 ]
	[ ! -e slow ]
}

@test "stopping a bare check stops the command it runs" {
	preflight check "Slow" "touch started; sleep 2; touch finished" >out 2>&1 &
	local checker=$!
	await started
	kill -TERM "$checker"
	wait "$checker" || true
	sleep 2

	[ ! -e finished ]
}
