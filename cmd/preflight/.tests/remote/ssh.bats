#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load helpers

@test "preflight's ssh gives up on a host that is down or silent" {
	write script "check \"Far\" \"true\" --remote localhost:$FAR"
	commit

	SSH_LOG="$BATS_TEST_TMPDIR/ssh.log" run ./script

	[ "$status" -eq 0 ]
	grep -q 'ConnectTimeout=15' "$BATS_TEST_TMPDIR/ssh.log"
	[ -z "$(grep -v -e '-o ConnectTimeout=15 -o ServerAliveInterval=15 -o ServerAliveCountMax=4' -e '^-G ' "$BATS_TEST_TMPDIR/ssh.log")" ]
}

@test "the user's ssh config sets its own wait for a host" {
	write script "check \"Far\" \"true\" --remote localhost:$FAR"
	commit
	printf 'Host localhost\n  ConnectTimeout 5\n' | cat - "$SSHD_DIR/ssh_config" >"$BATS_TEST_TMPDIR/ssh_config"

	SSH_CONFIG="$BATS_TEST_TMPDIR/ssh_config" SSH_LOG="$BATS_TEST_TMPDIR/ssh.log" run ./script

	[ "$status" -eq 0 ]
	[ -z "$(grep ConnectTimeout "$BATS_TEST_TMPDIR/ssh.log")" ]
	grep -q 'ServerAliveInterval=15' "$BATS_TEST_TMPDIR/ssh.log"
}

@test "a remote command that ends with 255 says the connection may be lost" {
	write script "check \"Far\" \"exit 255\" --remote localhost:$FAR"
	commit

	run ./script

	[ "$status" -eq 1 ]
	[[ "$output" == *"lost the connection to localhost, or the command exited 255"* ]]
}

@test "clears what a stopped group left on the far side" {
	write script "check \"Far\" \"true\" --remote localhost:$FAR"
	commit
	./script >/dev/null
	mkdir -p "$FAR/.git/preflight/runs/stopped/001-far"

	run ./script

	[ "$status" -eq 0 ]
	[ ! -e "$FAR/.git/preflight/runs/stopped" ]
}

@test "two repositories run at once without waiting on each other" {
	local one="$BATS_TEST_TMPDIR/one" two="$BATS_TEST_TMPDIR/two" meet="$BATS_TEST_TMPDIR/meet"
	printf '#!/usr/bin/env bash\nfor _ in $(seq 50); do ls "$@" >/dev/null 2>&1 && exit 0; sleep 0.1; done\nexit 1\n' >"$meet"
	chmod +x "$meet"
	for repo in "$one" "$two"; do
		git init --quiet "$repo"
		(cd "$repo" && write script "check \"Far\" \"true\" --remote localhost:$repo-far --remote-setup \"touch $repo.set; $meet $one.set $two.set\"" && commit)
	done

	(cd "$one" && ./script >out 2>&1) &
	local first=$!
	(cd "$two" && ./script >out 2>&1) &
	wait "$first" "$!"

	[[ "$(cat "$one/out" "$two/out")" != *"Waiting for another run"* ]]
	[[ "$(cat "$one/out")" == *"All checks passed"* ]]
	[[ "$(cat "$two/out")" == *"All checks passed"* ]]
}

@test "a remote group run from a terminal runs, fails and spins on the far side" {
	script --version 2>/dev/null | grep -q util-linux || skip "Needs util-linux's script, to give the script a terminal."
	write inner 'check "Slow" "echo far one; sleep 0.5; exit 3"'
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit

	run script -qec ./script /dev/null

	[[ "$(uncoloured)" == *"FAIL 3   Slow"* ]]
	[[ "$output" == *"⠋"* ]]
}
