# Copyright (c) 2026 Joseph Hale
# SPDX-License-Identifier: MPL-2.0

# shellcheck shell=bash

unset BASH_ENV
# shellcheck disable=SC2034
declare +x PREFLIGHT_RUN=1

check() { __preflight_declare check "$@"; }

__preflight_declare() {
	local __preflight_state="${PREFLIGHT_GROUP//[\\]//}/shell-state-$$-$RANDOM.bash"
	declare -F >"$__preflight_state"
	__preflight_snapshot "$__preflight_state" 2>/dev/null || :
	PREFLIGHT_STATE="$__preflight_state" preflight "$@"
}

__preflight_snapshot() {
	local __preflight_name __preflight_path __preflight_functions=() __preflight_sources=() __preflight_defined=()
	while read -r _ _ __preflight_name; do
		case "$__preflight_name" in
		check | group | skip | __preflight_*) ;;
		*) __preflight_functions+=("$__preflight_name") ;;
		esac
	done <"$1"
	if [ "${#__preflight_functions[@]}" -gt 0 ]; then
		__preflight_where "${__preflight_functions[@]}" >"$1"
	else
		: >"$1"
	fi
	while read -r __preflight_name _ __preflight_path; do
		case " ${__preflight_sources[*]-} " in
		*" $__preflight_path "*) ;;
		*)
			if __preflight_sourced "$__preflight_path"; then
				__preflight_sources+=("$__preflight_path")
			else
				__preflight_defined+=("$__preflight_name")
			fi
			;;
		esac
	done <"$1"
	__preflight_state "${#__preflight_sources[@]}" ${__preflight_sources[@]+"${__preflight_sources[@]}"} ${__preflight_defined[@]+"${__preflight_defined[@]}"} >"$1"
}

__preflight_where() {
	if shopt -q extdebug; then
		declare -F "$@"
	else
		shopt -s extdebug
		declare -F "$@"
		shopt -u extdebug
	fi
}

__preflight_sourced() {
	case "$1" in
	*/shell-state*.bash) return 1 ;;
	esac
	[ -f "$1" ] && ! [ "$1" -ef "$0" ]
}

# shellcheck disable=SC2016
__preflight_state() {
	local __preflight_count="$1" __preflight_path
	shift
	echo "unset BASH_ENV"
	echo "set +e"
	echo '__preflight_pwd=$PWD __preflight_group=${PREFLIGHT_GROUP-__preflight_unset}'
	for __preflight_path in "${@:1:__preflight_count}"; do
		printf 'source %q\n' "$__preflight_path"
	done
	shift "$__preflight_count"
	echo "exec 9>&2 2>/dev/null"
	__preflight_variables
	echo "exec 2>&9 9>&-"
	[ "$#" -eq 0 ] || declare -f "$@"
	echo 'PWD=$__preflight_pwd'
	echo 'if [ "$__preflight_group" = __preflight_unset ]; then unset PREFLIGHT_GROUP; else PREFLIGHT_GROUP=$__preflight_group; fi'
	echo "unset PREFLIGHT_RUN __preflight_pwd __preflight_group __preflight_state __preflight_name __preflight_path __preflight_count __preflight_functions __preflight_sources __preflight_defined"
	echo "exec 9>&2 2>/dev/null"
	shopt -p
	set +o
	echo "exec 2>&9 9>&-"
}

__preflight_variables() {
	local __preflight_name
	if [ "${BASH_VERSINFO[0]}" -ge 4 ]; then
		declare -p
	else
		for __preflight_name in $(compgen -v); do
			declare -p "$__preflight_name"
		done
	fi
}

group() { __preflight_declare group "$@"; }

skip() { preflight skip "$@"; }

readonly -f check group skip __preflight_declare __preflight_snapshot __preflight_where __preflight_sourced __preflight_state __preflight_variables
