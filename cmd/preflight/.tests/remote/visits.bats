#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load helpers

@test "a remote check runs with no input on the far side" {
	write script "check \"Input\" '[ -z \"\$(cat)\" ]' --remote localhost:$FAR"
	commit

	run bash -c 'printf "hello\n" | ./script'

	[ "$status" -eq 0 ]
}

@test "a run delivers to and sets up each machine once, and runs its checks there at once" {
	local marks="$BATS_TEST_TMPDIR"
	printf '#!/usr/bin/env bash\nfor _ in $(seq 50); do [ -e "$1" ] && exit 0; sleep 0.1; done\nexit 1\n' >meet
	chmod +x meet
	write script "check \"One\" \"touch $marks/one; ./meet $marks/two\" --remote localhost:$FAR --remote-setup \"echo >>$marks/setups\"
check \"Two\" \"touch $marks/two; ./meet $marks/one\" --remote localhost:$FAR --remote-setup \"echo >>$marks/setups\""
	commit

	SSH_LOG="$BATS_TEST_TMPDIR/ssh.log" run ./script

	[ "$status" -eq 0 ]
	[ "$(grep -c "git init" "$BATS_TEST_TMPDIR/ssh.log")" -eq 1 ]
	[ "$(wc -l <"$marks/setups")" -eq 1 ]
	[[ "$output" != *"Waiting for another run"* ]]
}

@test "another run waits until this run's checks on the machine finish" {
	write script "check \"Slow\" \"touch $BATS_TEST_TMPDIR/slow; sleep 2\" --remote localhost:$FAR"
	commit
	./script >/dev/null 2>&1 &
	local first=$!
	await "$BATS_TEST_TMPDIR/slow"

	run ./script
	wait "$first"

	[ "$status" -eq 0 ]
	[[ "$output" == *"Waiting for another run to finish with localhost:$FAR"* ]]
}
