#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

setup() {
	REPO="$(cd "$BATS_TEST_DIRNAME/../.." && pwd)"

	isolate_git
	mkdir "${BATS_TEST_TMPDIR:?}/repository"
	cd "$BATS_TEST_TMPDIR/repository"
	make_repository
}

isolate_git() {
	unset "${!GIT_@}" CI_CHANGED_FILES
	export GIT_AUTHOR_NAME=test GIT_AUTHOR_EMAIL=test@example.com
	export GIT_COMMITTER_NAME=test GIT_COMMITTER_EMAIL=test@example.com
}

make_repository() {
	git init --quiet --initial-branch=main .
	mkdir bin
	cp "$REPO/bin/narrow" "$REPO/bin/scopes" bin/
	printf 'a\n' >notes.md
	printf 'a\n' >other.md
	git add .
	git commit --quiet --message init
}

seen() {
	bin/narrow "$@" sh -c 'cat "${CI_CHANGED_FILES:-/dev/null}" >../seen'
}

@test "runs the command untouched without --diff" {
	run bin/narrow echo one --two

	[ "$status" -eq 0 ]
	[ "$output" = "one --two" ]
}

@test "drops --diff from the command's arguments" {
	run bin/narrow echo one --diff=working --two

	[ "$status" -eq 0 ]
	[ "$output" = "one --two" ]
}

@test "lists the working tree's changes, untracked files included" {
	printf 'b\n' >notes.md
	printf 'b\n' >new.md

	seen --diff=working

	[ "$(cat ../seen)" = "$(printf 'notes.md\nnew.md')" ]
}

@test "lists the changes since the merge-base with the default branch" {
	git checkout --quiet -b topic
	printf 'b\n' >notes.md
	git commit --quiet --all --message topic
	git checkout --quiet main
	printf 'b\n' >other.md
	git commit --quiet --all --message main
	git checkout --quiet topic

	seen --diff

	[ "$(cat ../seen)" = "notes.md" ]
}

@test "lists the changes since the merge-base with a commit" {
	printf 'b\n' >notes.md
	git commit --quiet --all --message second

	seen --diff=HEAD~1

	[ "$(cat ../seen)" = "notes.md" ]
}

@test "lists nothing, so every check runs, when a file could fail any check" {
	printf 'b\n' >unknown.txt

	run seen --diff=working

	[ "$status" -eq 0 ]
	[ ! -s ../seen ]
	[[ "$output" == *"Running every check"* ]]
}

@test "refuses a --diff that names no commit" {
	run bin/narrow --diff=nowhere true

	[ "$status" -eq 2 ]
	[[ "$output" == *"--diff=nowhere names no commit"* ]]
}

@test "keeps a check's git init from turning a hook's repository bare" {
	local diff gitdir
	git worktree add --quiet ../linked
	mkdir ../elsewhere
	cd ../linked
	gitdir="$(cd "$(git rev-parse --git-dir)" && pwd)"

	for diff in "" --diff=working; do
		GIT_DIR="$gitdir" GIT_INDEX_FILE="$gitdir/index" \
			bin/narrow $diff sh -c 'cd ../elsewhere && git init --quiet'
		[ "$(git config --get core.bare)" = false ] || {
			echo "turned bare under: ${diff:-no diff}"
			return 1
		}
	done
}
