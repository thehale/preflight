#!/usr/bin/env bats
# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

setup() {
	SCOPES="$BATS_TEST_DIRNAME/../scopes"
}

scopes_of() {
	printf '%s\n' "$@" | "$SCOPES" | paste -s -d ' ' -
}

@test "puts Markdown in the markdown scope alone" {
	[ "$(scopes_of README.md .agents/skills/add-a-check/SKILL.md)" = "markdown" ]
}

@test "puts Go in the go scope" {
	[ "$(scopes_of machine/machine.go cmd/preflight/.tests/run.bats)" = "go" ]
}

@test "puts the module files in the go and dependencies scopes" {
	[ "$(scopes_of go.sum)" = "dependencies go" ]
}

@test "puts the embedded prelude in both the bash and go scopes" {
	[ "$(scopes_of internal/collect/prelude.bash)" = "bash go" ]
}

@test "puts a check's helper in the scope of that check, and in bash" {
	[ "$(scopes_of bin/check/gotest)" = "bash go-test" ]
	[ "$(scopes_of bin/check/markdownlint)" = "bash markdown" ]
}

@test "puts a bats suite in the bash scope" {
	[ "$(scopes_of bin/check/.tests/shebang.bats)" = "bash" ]
}

@test "puts workflows in the actions and yaml scopes" {
	[ "$(scopes_of .github/workflows/ci.yml)" = "actions yaml" ]
}

@test "puts the GoReleaser config in the go-build scope alone" {
	[ "$(scopes_of .goreleaser.yaml)" = "go-build" ]
}

@test "puts what every check runs through in all" {
	local path
	for path in bin/ci bin/narrow bin/scopes bin/affects bin/check/changed \
		bin/lib/tools bin/setup mise.toml; do
		[[ " $(scopes_of "$path") " == *" all "* ]] || {
			echo "not in all: $path"
			return 1
		}
	done
}

@test "puts a file no rule names in all" {
	[ "$(scopes_of docs/preflight-logo.svg)" = "all" ]
	[ "$(scopes_of bin/deleted-script)" = "all" ]
}

@test "lists each scope once across many files" {
	[ "$(scopes_of README.md AGENTS.md machine/machine.go)" = "go markdown" ]
}

@test "lists nothing for no files" {
	[ -z "$(printf '' | "$SCOPES")" ]
}
