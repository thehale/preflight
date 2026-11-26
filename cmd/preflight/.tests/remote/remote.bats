#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

bats_require_minimum_version 1.5.0

load ../helpers

setup_file() {
	local sshd
	sshd="$(command -v sshd || echo /usr/sbin/sshd)"
	[ -x "$sshd" ] || skip "Needs sshd."

	build
	serve "$sshd"
}

serve() {
	export SSHD_DIR="$BATS_FILE_TMPDIR/sshd"
	mkdir -p "$SSHD_DIR"
	keys
	configure "$(port)"
	"$1" -D -f "$SSHD_DIR/sshd_config" -E "$SSHD_DIR/sshd.log" </dev/null >/dev/null 2>&1 3>&- &
	export SSHD_PID=$!
	wrap "$(command -v ssh)"
	listening
}

keys() {
	ssh-keygen -q -t ed25519 -N '' -f "$SSHD_DIR/host"
	ssh-keygen -q -t ed25519 -N '' -f "$SSHD_DIR/client"
	cp "$SSHD_DIR/client.pub" "$SSHD_DIR/authorized_keys"
}

port() {
	echo $((20000 + RANDOM % 30000))
}

configure() {
	cat >"$SSHD_DIR/sshd_config" <<-CONFIG
		Port $1
		ListenAddress 127.0.0.1
		HostKey $SSHD_DIR/host
		AuthorizedKeysFile $SSHD_DIR/authorized_keys
		PidFile $SSHD_DIR/sshd.pid
		StrictModes no
		UsePAM no
		PasswordAuthentication no
		KbdInteractiveAuthentication no
		SetEnv PATH="$BATS_FILE_TMPDIR/bin:$PATH"
	CONFIG
	cat >"$SSHD_DIR/ssh_config" <<-CONFIG
		Host localhost
		  HostName 127.0.0.1
		  Port $1
		  IdentityFile $SSHD_DIR/client
		  IdentitiesOnly yes
		  UserKnownHostsFile $SSHD_DIR/known_hosts
		  StrictHostKeyChecking accept-new
		  BatchMode yes
	CONFIG
}

wrap() {
	printf '#!/usr/bin/env bash\nprintf "%%s\\n" "$*" >>"${SSH_LOG:-/dev/null}"\nconfig=%q\nexec %q -F "${SSH_CONFIG:-$config}" "$@"\n' \
		"$SSHD_DIR/ssh_config" "$1" >"$BATS_FILE_TMPDIR/bin/ssh"
	chmod +x "$BATS_FILE_TMPDIR/bin/ssh"
}

listening() {
	local tries=0
	until "$BATS_FILE_TMPDIR/bin/ssh" localhost true 2>/dev/null; do
		((tries += 1))
		((tries < 50)) || return 1
		sleep 0.1
	done
}

teardown_file() {
	if [[ -n "${SSHD_PID:-}" ]]; then
		kill "$SSHD_PID"
	fi
}

setup() {
	isolate
	contain
	FAR="$BATS_TEST_TMPDIR/far"

	mkdir -p "$HOME" "$BATS_TEST_TMPDIR/repo"
	cd "$BATS_TEST_TMPDIR/repo"
	git init --quiet
}

contain() {
	export HOME="$BATS_TEST_TMPDIR/home" XDG_CACHE_HOME="$BATS_TEST_TMPDIR/cache"
	export GIT_CONFIG_GLOBAL=/dev/null GIT_AUTHOR_NAME=Test GIT_AUTHOR_EMAIL=test@example.com
	export GIT_COMMITTER_NAME=Test GIT_COMMITTER_EMAIL=test@example.com
}

write() {
	printf '#!/usr/bin/env bash\nset -euo pipefail\nPATH=%q:"$PATH"\n%s\n%s\n' "$BATS_FILE_TMPDIR/bin" \
		'[[ -n "${PREFLIGHT_RUN:-}" ]] || exec preflight run "$0" "$@"' "$2" >"$1"
	chmod +x "$1"
}

commit() {
	git add -A
	git commit --quiet -m "Scripts"
}

@test "a remote check runs on the far side and comes back as one row" {
	write script "check \"Far\" \"pwd\" --remote localhost:$FAR"
	commit

	run ./script

	[ "$status" -eq 0 ]
	[[ "$output" == *"$FAR"* ]]
	[[ "$(uncoloured)" == *"PASS 0 Far"* ]]
}

@test "a remote group's rows and logs come back nested under it" {
	write inner 'check "Inner" "echo from the far side; exit 3"'
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *$'\n==> Far: Inner echo from the far side; exit 3\n'* ]]
	[[ "$(uncoloured)" == *"FAIL 3   Inner"* ]]
	[ "$(grep -c "Summary" <<<"$output")" -eq 1 ]
	[ "$(cat "$TMPDIR"/preflight-*/001-far/001-inner/log)" == "from the far side" ]
	[ -z "$(ls "$FAR/.git/preflight/runs")" ]
}

@test "a remote group's command declares its rows as it would here" {
	printf '#!/usr/bin/env bash\npreflight check "Plain" "exit 3"\n' >plain
	chmod +x plain
	write script "group \"Script\" \"./plain\" --remote localhost:$FAR
group \"Inline\" 'check \"Inline\" \"exit 4\"' --remote localhost:$FAR"
	commit

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 3   Plain"* ]]
	[[ "$(uncoloured)" == *"FAIL 4   Inline"* ]]
}

@test "a failure on the far side fails the group" {
	write inner 'check "Inner" "exit 3"'
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 3   Inner"* ]]
}

@test "the far side takes the run's settings" {
	write inner 'skip "Inner" "Needs a Mac."'
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit

	run ./script --skips-are-failures

	[ "$status" -eq 1 ]
	[[ "$output" == *"Skips count as failures"* ]]
}

@test "a remote group's script collects its own state on the far side" {
	write inner 'check "Inner" "! declare -F near && [ -z \"\${secret:-}\" ]"'
	write script "near() { :; }
secret=\"not exported\"
group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit

	run ./script

	[ "$status" -eq 0 ]
}

@test "the far side runs its own --remote where it is" {
	write inner 'check "Again" "echo not forwarded" --remote localhost:/nowhere'
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit

	run ./script

	[ "$status" -eq 0 ]
	[[ "$(uncoloured)" == *"PASS 0   Again"* ]]
}

@test "a named destination is looked up in the environment" {
	write script 'check "Far" "pwd" --remote here'
	commit

	PREFLIGHT_REMOTE_HERE="localhost:$FAR" run ./script

	[ "$status" -eq 0 ]
	[[ "$output" == *"$FAR"* ]]
}

@test "setup output stays out of the check's log" {
	write script "check \"Far\" \"echo checking; false\" --remote localhost:$FAR --remote-setup \"echo setting up\""
	commit

	run ./script

	[ "$status" -eq 1 ]
	[ "$(cat "$TMPDIR"/preflight-*/001-far/log)" == "checking" ]
	[ "$(cat "$TMPDIR"/preflight-*/001-far/setup.log)" == "setting up" ]
}

@test "a failed setup fails the check with an exit code of its own and says why" {
	write script "check \"Far\" \"echo never\" --remote localhost:$FAR --remote-setup \"echo broken; exit 3\""
	commit

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 125 Far"* ]]
	[[ "$output" == *"remote setup exited 3"* ]]
	[[ "$output" == *"broken"* ]]
	[ ! -e "$TMPDIR"/preflight-*/001-far/log ]
}

@test "every check that shares a failed setup shows its log" {
	write script "check \"One\" \"true\" --remote localhost:$FAR --remote-setup \"echo broken; exit 3\"
check \"Two\" \"true\" --remote localhost:$FAR --remote-setup \"echo broken; exit 3\""
	commit

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 125 One"* ]]
	[[ "$(uncoloured)" == *"FAIL 125 Two"* ]]
	[ "$(grep -c '^broken$' <<<"$(uncoloured)")" -eq 2 ]
}

@test "a malformed address fails the check as a machine that was never reached" {
	write script 'check "Far" "echo never" --remote "localhost:"'
	commit

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 125 Far"* ]]
	[[ "$output" == *"name a checkout on the far side"* ]]
	[[ "$output" != *$'\n'"never"$'\n'* ]]
}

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
	printf '#!/usr/bin/env bash\nPATH=%q:"$PATH"\npreflight remote nowhere -- sleep 5; echo AFTER\n' \
		"$BATS_FILE_TMPDIR/bin" >script
	chmod +x script

	set -m
	./script >out 2>&1 &
	local running=$!
	sleep 1
	kill -INT -- "-$running"
	local code=0
	wait "$running" || code=$?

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
	local moved
	moved="$(git -C "$FAR" rev-parse HEAD)"
	echo two >version
	commit

	run ./script

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 125 Far"* ]]
	[ "$(git -C "$FAR" rev-parse HEAD)" = "$moved" ]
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

@test "stopping preflight during setup runs no command after it" {
	git commit --quiet --allow-empty -m "Empty"
	preflight remote --setup "sleep 2" "localhost:$FAR" -- touch ran >/dev/null 2>&1 &
	local relay=$!
	sleep 1

	kill -TERM "$relay"
	wait "$relay" || true
	sleep 2

	[ ! -e "$FAR/ran" ]
}

@test "stopping preflight while it waits its turn runs nothing" {
	git commit --quiet --allow-empty -m "Empty"
	preflight remote --setup "sleep 2" "localhost:$FAR" -- true >/dev/null 2>&1 &
	local first=$!
	sleep 1
	preflight remote "localhost:$FAR" -- touch ran >waiting 2>&1 &
	local second=$!
	sleep 0.5

	kill -INT "$second"
	wait "$second" || true
	wait "$first"

	[[ "$(cat waiting)" == *"Waiting for another run"* ]]
	[ ! -e "$FAR/ran" ]
}

@test "preflight remote hands the command its input" {
	git commit --quiet --allow-empty -m "Empty"

	run bash -c "printf hello | preflight remote localhost:$FAR -- cat"

	[ "$status" -eq 0 ]
	[ "$output" == "hello" ]
}

@test "Ctrl-C during a remote group stops the run here" {
	script --version 2>/dev/null | grep -q util-linux || skip "Needs util-linux's script, to type Ctrl-C."
	write inner 'check "Slow" "sleep 5"'
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR; check \"After\" \"true\""
	commit

	run bash -c "{ sleep 2; printf '\\003'; sleep 5; } | script -qec ./script /dev/null"

	[[ "$output" == *"Slow"* ]]
	[[ "$output" != *"==> After"* ]]
	[[ "$output" == *"Ctrl-C stopped the run"* ]]
}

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
	write script "check \"Slow\" \"sleep 2\" --remote localhost:$FAR"
	commit
	./script >/dev/null 2>&1 &
	local first=$!
	sleep 1

	run ./script
	wait "$first"

	[ "$status" -eq 0 ]
	[[ "$output" == *"Waiting for another run to finish with localhost:$FAR"* ]]
}

@test "a fix run brings a remote group's fixes into the working tree" {
	echo one >tracked
	echo bye >gone
	write inner 'check "Inner" "true" --fix "echo fixed >>tracked; rm gone; echo new >made"'
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit

	run ./script --fix

	[ "$status" -eq 0 ]
	[ "$(cat tracked)" == "$(printf 'one\nfixed')" ]
	[ ! -e gone ]
	[ "$(cat made)" == "new" ]
	[ -z "$(git -C "$FAR" status --porcelain)" ]
	run ./script
	[ "$status" -eq 0 ]
}

@test "a remote check's fixer that exists only on the far side fixes the working tree" {
	echo messy >code
	printf '#!/bin/sh\necho tidy >code\n' >"$BATS_TEST_TMPDIR/tidy"
	chmod +x "$BATS_TEST_TMPDIR/tidy"
	write script "check \"Format\" \"grep -qx tidy code\" --fix \".git/farbin/tidy\" --remote localhost:$FAR --remote-setup \"mkdir -p .git/farbin && cp $BATS_TEST_TMPDIR/tidy .git/farbin/\""
	commit

	run ./script --fix

	[ "$status" -eq 0 ]
	[ ! -e .git/farbin ]
	[ "$(cat code)" == "tidy" ]
}

@test "remote fixes that clash with local edits fail the group and leave the working tree alone" {
	echo one >tracked
	write inner 'check "Inner" "true" --fix "echo far >tracked"'
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit
	echo local >tracked

	run ./script --fix

	[ "$status" -eq 1 ]
	[[ "$(uncoloured)" == *"FAIL 2 Far"* ]]
	[[ "$output" == *"do not apply here"* ]]
	[ "$(cat tracked)" == "local" ]
	grep -q '^+far$' "$TMPDIR"/preflight-*/001-far/fixes.patch
	[ -z "$(git -C "$FAR" status --porcelain)" ]
}

@test "each remote group's fixes land before the fixer after it runs" {
	echo a >one
	echo b >two
	write first 'check "Fix" "true" --fix "echo far >one"'
	write second 'check "Fix" "true" --fix "echo far >two"'
	write script "group \"First\" \"./first\" --remote localhost:$FAR
group \"Second\" \"./second\" --remote localhost:$FAR
check \"After\" \"true\" --fix \"cat one two >seen\""
	commit

	run ./script --fix

	[ "$status" -eq 0 ]
	[ "$(cat seen)" == "$(printf 'far\nfar')" ]
}

@test "a remote group with nothing to fix leaves the working tree alone" {
	write inner 'check "Inner" "true"'
	write script "group \"Far\" \"./inner\" --remote localhost:$FAR"
	commit

	run ./script --fix

	[ "$status" -eq 0 ]
	[ -z "$(git status --porcelain)" ]
}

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
	local one="$BATS_TEST_TMPDIR/one" two="$BATS_TEST_TMPDIR/two"
	for repo in "$one" "$two"; do
		git init --quiet "$repo"
		(cd "$repo" && write script "check \"Far\" \"true\" --remote localhost:$repo-far --remote-setup \"sleep 2\"" && commit)
	done

	(cd "$one" && ./script >out 2>&1) &
	(cd "$two" && ./script >out 2>&1) &
	local started=$SECONDS
	wait

	((SECONDS - started < 4))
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
