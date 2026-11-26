# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

# shellcheck shell=bash disable=SC2016,SC2034

load ../helpers

setup_file() {
	local sshd
	sshd="$(command -v sshd || echo /usr/sbin/sshd)"
	[ -x "$sshd" ] || skip "Needs sshd."

	build
	serve "$sshd"
}

serve() {
	prepare
	spawn "$1"
	reach
}

prepare() {
	export SSHD_DIR="$BATS_FILE_TMPDIR/sshd"
	mkdir -p "$SSHD_DIR"
	keys
	configure "$(port)"
}

keys() {
	ssh-keygen -q -t ed25519 -N '' -f "$SSHD_DIR/host"
	ssh-keygen -q -t ed25519 -N '' -f "$SSHD_DIR/client"
	cp "$SSHD_DIR/client.pub" "$SSHD_DIR/authorized_keys"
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

port() {
	echo $((20000 + RANDOM % 30000))
}

spawn() {
	"$1" -D -f "$SSHD_DIR/sshd_config" -E "$SSHD_DIR/sshd.log" </dev/null >/dev/null 2>&1 3>&- &
	export SSHD_PID=$!
}

reach() {
	wrap "$(command -v ssh)"
	listening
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
	cd "$BATS_TEST_TMPDIR/repo" || return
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
