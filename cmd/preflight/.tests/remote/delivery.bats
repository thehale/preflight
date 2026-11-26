#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load helpers

@test "says when uncommitted work stays behind" {
	write script "check \"Far\" \"true\" --remote localhost:$FAR"
	commit
	echo change >notes

	run ./script

	[[ "$output" == *"Anything not committed stays here"* ]]
}

@test "delivers each new commit to the same checkout" {
	write script "check \"Far\" \"cat version\" --remote localhost:$FAR"
	echo one >version
	commit
	./script >/dev/null
	echo two >version
	commit

	run ./script

	[[ "$output" == *"two"* ]]
}

@test "preflight remote relays output and exit code outside a run" {
	git commit --quiet --allow-empty -m "Empty"

	run preflight remote "localhost:$FAR" -- bash -c 'echo "from $PWD"; exit 4'

	[ "$status" -eq 4 ]
	[[ "$output" == *"from $FAR"* ]]
}

@test "preflight remote runs here when its destination is unset" {
	run preflight remote nowhere -- echo here

	[ "$status" -eq 0 ]
	[ "$output" == "here" ]
}

@test "an interrupt stops the script during preflight remote" {
	printf '#!/usr/bin/env bash\nPATH=%q:"$PATH"\npreflight remote nowhere -- bash -c "touch started; sleep 5"; echo AFTER\n' \
		"$BATS_FILE_TMPDIR/bin" >script
	chmod +x script

	interrupt INT started ./script

	[ "$code" -eq 130 ]
	[[ "$(cat out)" != *"AFTER"* ]]
}

@test "preflight remote hands every word after -- to the command" {
	git commit --quiet --allow-empty -m "Empty"

	run preflight remote "localhost:$FAR" -- printf '%s\n' --setup 'touch injected' </dev/null

	[ "$status" -eq 0 ]
	[ "${lines[0]}" == "--setup" ]
	[ ! -e "$FAR/injected" ]
}

@test "a far checkout with unstaged changes to a tracked file is refused" {
	write script "check \"Far\" \"true\" --remote localhost:$FAR"
	echo one >tracked
	git add tracked
	commit
	./script >/dev/null
	echo changed >"$FAR/tracked"

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 125 Far"* ]]
	[[ "$output" == *"$FAR has uncommitted changes, so preflight leaves it alone"* ]]
	[ "$(cat "$FAR/tracked")" == "changed" ]
}

@test "a far checkout with staged changes to a tracked file is refused" {
	write script "check \"Far\" \"true\" --remote localhost:$FAR"
	echo one >tracked
	git add tracked
	commit
	./script >/dev/null
	echo changed >"$FAR/tracked"
	git -C "$FAR" add tracked

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 125 Far"* ]]
	[[ "$output" == *"$FAR has uncommitted changes, so preflight leaves it alone"* ]]
	[ "$(cat "$FAR/tracked")" == "changed" ]
}

@test "a non-empty clean checkout preflight did not make is used" {
	write script "check \"Far\" \"cat version\" --remote localhost:$FAR"
	echo one >version
	commit
	git clone --quiet "$BATS_TEST_TMPDIR/repo" "$FAR"
	echo two >version
	commit

	run ./script

	[ "$status" -eq 0 ]
	[[ "$output" == *"two"* ]]
}

@test "a far branch that moved since preflight pushed it is refused" {
	write script "check \"Far\" \"true\" --remote localhost:$FAR"
	echo one >version
	commit
	./script >/dev/null
	(cd "$FAR" && echo mine >version && git add version && git commit --quiet -m "Far change")
	local far_head
	far_head="$(git -C "$FAR" rev-parse HEAD)"
	echo two >version
	commit

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 125 Far"* ]]
	[ "$(git -C "$FAR" rev-parse HEAD)" = "$far_head" ]
}

@test "amending the local commit still pushes on the next remote run" {
	write script "check \"Far\" \"cat version\" --remote localhost:$FAR"
	echo one >version
	commit
	./script >/dev/null
	echo two >version
	git add -A
	git commit --quiet --amend -m "Scripts"

	run ./script

	[ "$status" -eq 0 ]
	[[ "$output" == *"two"* ]]
}

@test "a remote run from a detached HEAD runs on the far side" {
	write script "check \"Far\" \"pwd\" --remote localhost:$FAR"
	commit
	git checkout --quiet --detach

	run ./script

	[ "$status" -eq 0 ]
	[[ "$output" == *"$FAR"* ]]
}
