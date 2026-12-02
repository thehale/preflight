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

snapshot() {
	{
		git status --porcelain --untracked-files=all
		git diff
		git diff --cached
		cat notes.md other.md new.md 2>/dev/null
		git stash list
	} >"$1"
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

@test "lists only the staged changes under --diff=staged" {
	printf 'b\n' >notes.md
	git add notes.md
	printf 'b\n' >other.md

	seen --diff=staged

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

@test "refuses --fix with --diff=staged" {
	run bin/narrow --diff=staged true --fix

	[ "$status" -eq 2 ]
	[[ "$output" == *"--diff=working --fix"* ]]
}

@test "shows the command only what is staged" {
	printf 'b\n' >notes.md
	git add notes.md
	printf 'c\n' >notes.md
	printf 'b\n' >other.md
	printf 'b\n' >new.md

	bin/narrow --diff=staged sh -c 'cat notes.md other.md; ls new.md 2>&1 || true' >../seen 2>/dev/null

	[ "$(head -n 2 ../seen)" = "$(printf 'b\na')" ]
	[[ "$(tail -n 1 ../seen)" == *"No such file"* ]]
}

@test "restores unstaged and untracked work after the command passes" {
	printf 'b\n' >notes.md
	git add notes.md
	printf 'c\n' >notes.md
	printf 'b\n' >other.md
	printf 'b\n' >new.md
	snapshot ../before

	run bin/narrow --diff=staged true

	[ "$status" -eq 0 ]
	snapshot ../after
	diff ../before ../after
}

@test "restores unstaged and untracked work after the command fails" {
	printf 'b\n' >notes.md
	git add notes.md
	printf 'c\n' >notes.md
	printf 'b\n' >new.md
	snapshot ../before

	run bin/narrow --diff=staged false

	[ "$status" -eq 1 ]
	snapshot ../after
	diff ../before ../after
}

@test "restores unstaged and untracked work after an interrupt" {
	printf 'b\n' >notes.md
	git add notes.md
	printf 'c\n' >notes.md
	printf 'b\n' >new.md
	snapshot ../before

	run bin/narrow --diff=staged sh -c 'kill -INT $PPID; kill -INT $$'

	[ "$status" -eq 130 ]
	snapshot ../after
	diff ../before ../after
}

@test "keeps the work stashed when the command changed the files" {
	printf 'b\n' >notes.md
	git add notes.md
	printf 'c\n' >notes.md

	run bin/narrow --diff=staged sh -c 'printf "d\n" >other.md'

	[[ "$output" == *"git stash apply --index $(git rev-parse refs/stash)"* ]]
	git reset --quiet --hard
	git stash apply --quiet --index "$(git rev-parse refs/stash)"
	[ "$(cat notes.md)" = "c" ]
	[ "$(git show :notes.md)" = "b" ]
}

@test "stashes nothing when only staged changes exist" {
	printf 'b\n' >notes.md
	git add notes.md

	run bin/narrow --diff=staged true

	[ "$status" -eq 0 ]
	[[ "$output" != *"Stashed"* ]]
	[ "$(git diff --cached --name-only)" = "notes.md" ]
}

@test "refuses to stash over an ignored file where a deletion is staged" {
	rm notes.md
	git add notes.md
	echo notes.md >.git/info/exclude
	printf 'precious\n' >notes.md
	printf 'b\n' >other.md

	run bin/narrow --diff=staged true

	[ "$status" -eq 2 ]
	[[ "$output" == *"notes.md"* ]]
	[ "$(cat notes.md)" = "precious" ]
	[ -z "$(git stash list)" ]
}

@test "keeps a check's git init from turning a hook's repository bare" {
	local diff gitdir
	git worktree add --quiet ../linked
	mkdir ../elsewhere
	cd ../linked
	gitdir="$(cd "$(git rev-parse --git-dir)" && pwd)"

	for diff in "" --diff=staged; do
		GIT_DIR="$gitdir" GIT_INDEX_FILE="$gitdir/index" \
			bin/narrow $diff sh -c 'cd ../elsewhere && git init --quiet'
		[ "$(git config --get core.bare)" = false ] || {
			echo "turned bare under: ${diff:-no diff}"
			return 1
		}
	done
}

@test "refuses to stash over an ignored dangling symlink where a deletion is staged" {
	rm notes.md
	git add notes.md
	echo notes.md >.git/info/exclude
	ln -s nowhere notes.md
	printf 'b\n' >other.md

	run bin/narrow --diff=staged true

	[ "$status" -eq 2 ]
	[ "$(readlink notes.md)" = "nowhere" ]
}

@test "refuses, leaving an older stash alone, when git stash sets nothing aside" {
	printf 'old\n' >other.md
	git stash push --quiet
	local older
	older="$(git rev-parse refs/stash)"
	printf 'b\n' >notes.md
	git add notes.md
	printf 'c\n' >notes.md
	mkdir ../fake
	printf '#!/bin/sh\n[ "$1 $2" = "stash push" ] && exit 0\nexec %s "$@"\n' "$(command -v git)" >../fake/git
	chmod +x ../fake/git

	PATH="$PWD/../fake:$PATH" run bin/narrow --diff=staged true

	[ "$status" -eq 1 ]
	[ "$(git rev-parse refs/stash)" = "$older" ]
	[ "$(git stash list | wc -l)" -eq 1 ]
	[ "$(cat notes.md)" = "c" ]
}

@test "keeps a file the command made where a deletion is staged" {
	rm notes.md
	git add notes.md
	printf 'c\n' >other.md

	run bin/narrow --diff=staged sh -c 'printf "made\n" >notes.md'

	[ "$(cat notes.md)" = "made" ]
	[ "$(cat other.md)" = "c" ]
	[ -z "$(git stash list)" ]
}

@test "keeps the work stashed when the command made a file it would overwrite" {
	printf 'b\n' >notes.md
	git add notes.md
	printf 'mine\n' >new.md

	run bin/narrow --diff=staged sh -c 'printf "made\n" >new.md'

	[[ "$output" == *"Left your unstaged and untracked work in stash"* ]]
	[ "$(cat new.md)" = "made" ]
	[ "$(git show "refs/stash^3:new.md")" = "mine" ]
}

@test "restores an empty untracked directory" {
	printf 'b\n' >notes.md
	git add notes.md
	printf 'c\n' >notes.md
	mkdir -p empty nested/deeper

	run bin/narrow --diff=staged true

	[ "$status" -eq 0 ]
	[ -d empty ]
	[ -d nested/deeper ]
	[ -z "$(git stash list)" ]
}
