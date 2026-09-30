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
```

A check runs in the script's own shell, and a failure does not stop the
script. A group runs another script and nests its rows. The run exits 1 when
anything failed.

```bash
bin/ci --skips-are-failures  # a skip fails the run
bin/ci --verbose             # full output instead of a spinner
```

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
