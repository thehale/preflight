<!--
Copyright (c) 2026 Joseph Hale
SPDX-License-Identifier: MPL-2.0
-->

<div align="center">

# preflight

A cross-platform local CI runner.

<!-- BADGES -->
[![License: MPL-2.0](https://badgen.net/github/license/thehale/preflight)](https://github.com/thehale/preflight/blob/main/LICENSE)
[![Sponsor thehale on GitHub](https://badgen.net/badge/icon/Sponsor/pink?icon=github&label)](https://github.com/sponsors/thehale)
[![Joseph Hale's software engineering blog](https://jhale.dev/badges/website.svg)](https://jhale.dev)
[![Follow Joseph Hale on LinkedIn](https://jhale.dev/badges/follow.svg)](https://www.linkedin.com/comm/mynetwork/discovery-see-all?usecase=PEOPLE_FOLLOWS&followMember=thehale)
</div>

## Why `preflight`?

- **Powerful local CI**: Dev machines are powerful. For many projects local
  CI is much faster than a remote CI.
- **Robust feedback for humans and coding agents**: Local checks can improve
  iteration speed.
- **Plain old Bash**: Use a real scripting language instead of YAML.
- **Delegate to other machines**: Pass build steps to run on ssh-accessible
  Windows, macOS or Linux machines.

## Quickstart

Write the checks in a bash script. `init` takes preflight's own flags out of
the arguments and hands the script the rest.

```bash
#!/usr/bin/env bash
set -euo pipefail

eval "$(preflight init -- "$@")"

# Write a `check` for each validation in your local CI
check "Bash: Lint" "git ls-files '*.sh' | xargs shellcheck"

# `skip` any steps that aren't applicable on this machine
skip "Windows: Sign" "Needs the code-signing certificate."

# Call out to another `preflight` script as a nested set of checks
group "Android" "bin/android/ci"

# Delegate OS specific tasks to a remote machine.
check "iOS: Build" "bin/ios/build" --remote ios --remote-setup "bin/setup ios"
group "macOS" "bin/macos/ci" --remote macos --remote-setup "bin/setup macos"
```

```console
$ bin/ci
...
==> Summary <==

PASS 0 Bash: Lint git ls-files '*.sh' | xargs shellcheck (0.21s)
SKIP - Windows: Sign Needs the code-signing certificate. (-)
PASS 0 Android bin/android/ci (41.07s)
PASS 0   Android: Test ./gradlew test (40.95s)
PASS 0 iOS: Build bin/ios/build (84.12s)
PASS 0 macOS bin/macos/ci (63.40s)
PASS 0   macOS: Test swift test (58.12s)
TOTAL (189.05s)

No checks failed. This machine could not run the ones marked SKIP.
Each check's output is in /tmp/preflight-2892429638
```

A check runs in the script's own shell, and a failure does not stop the
script. A group runs another script and nests its rows. The run exits 1 when
anything failed.

```bash
bin/ci --skips-are-failures  # a skip fails the run
bin/ci --verbose             # full output instead of a spinner
NO_COLOR=1 bin/ci            # no color, even at a terminal
```

preflight colors its output only on a terminal, and draws a spinner only
there. `preflight help` lists every command, and `preflight help COMMAND`
gives one command's usage.

## Installation

```bash
mise use github:thehale/preflight
```

Or with Go:

```bash
go install github.com/thehale/preflight/cmd/preflight@latest
```

On Windows, preflight runs in Git Bash.

## Configuration

### Remote Machines

`--remote NAME` runs a check or group on the machine that
`PREFLIGHT_REMOTE_NAME` names, in the gitignored `mise.local.toml`:

```toml
[env]
PREFLIGHT_REMOTE_MACOS = "you@your-mac:Work/you/preflight"
```

preflight pushes the current branch to the branch of that name in the
checkout there, checks it out, runs the setup, then runs the command. It leaves
alone a checkout with uncommitted changes, and a branch that someone moved there
since preflight last pushed it. Unset, the command runs here instead. If the
address is malformed, or the machine cannot be reached, delivered to or set
up, the command never runs and its row fails with 125, the code `env` and
`timeout` use when they fail before running a command. Give each machine a
checkout of its own.

The far machine needs `bash`, `git`, `tar` and `preflight` on its PATH, which
the setup can install. On Windows, its ssh server's default shell must be Git
Bash.

```bash
preflight remote macos -- bin/macos/dev  # outside a script too
PREFLIGHT_REMOTE=0 bin/ci               # keep every --remote here
```

### Without `eval`

```bash
PREFLIGHT_SESSION="$(preflight start)"
export PREFLIGHT_SESSION
trap 'preflight finish "$?"; exit "$?"' EXIT

preflight check "Bash: Lint" "git ls-files '*.sh' | xargs shellcheck"
```

`preflight check` and `preflight group` run the command in a fresh bash.
`start` takes `--name`, `--skips-are-failures` and `--verbose` itself.

To run a command in the script's own shell instead:

```bash
preflight begin "Lint" "shellcheck bin/ci"
shellcheck bin/ci 2>&1 | preflight watch
preflight end "${PIPESTATUS[0]}"
```

`end` takes the command's exit code, which only the shell knows, and records
it on the row `begin` opened.

## Contributing

```bash
bin/setup     # Install the tools
bin/ci        # Run the checks
bin/ci --fix  # Fix what can be fixed automatically
```

Name a Mac and a Windows machine in `mise.local.toml`, which `bin/setup`
writes from `mise.local.toml.dist`, and `bin/ci` runs the tests there too.

## License

Copyright (c) 2026 Joseph Hale, All Rights Reserved

Provided under the terms of the [Mozilla Public License, version 2.0](./LICENSE)

<details>

<summary><b>What does the MPL-2.0 license allow/require?</b></summary>

### TL;DR

You can use files from this project in both open source and proprietary
applications, provided you include the above attribution. However, if
you modify any code in this project, or copy blocks of it into your own
code, you must publicly share the resulting files (note, not your whole
program) under the MPL-2.0. The best way to do this is via a Pull
Request back into this project.

If you have any other questions, you may also find Mozilla's [official
FAQ](https://www.mozilla.org/en-US/MPL/2.0/FAQ/) for the MPL-2.0 license
insightful.

If you dislike this license, you can contact me about negotiating a paid
contract with different terms.

**Disclaimer:** This TL;DR is just a summary. All legal questions
regarding usage of this project must be handled according to the
official terms specified in the `LICENSE` file.

### Why the MPL-2.0 license?

I believe that an open-source software license should ensure that code
can be used everywhere.

Strict copyleft licenses, like the GPL family of licenses, fail to
fulfill that vision because they only permit code to be used in other
GPL-licensed projects. Permissive licenses, like the MIT and Apache
licenses, allow code to be used everywhere but fail to prevent
proprietary or GPL-licensed projects from limiting access to any
improvements they make.

In contrast, the MPL-2.0 license allows code to be used in any software
project, while ensuring that any improvements remain available for
everyone.

</details>
