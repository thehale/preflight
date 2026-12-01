<!--
Copyright (c) 2026 Joseph Hale
SPDX-License-Identifier: MPL-2.0
-->

<div align="center">


# preflight

<img src="./docs/preflight-logo.svg" width="128" alt="The logo of the preflight project -- a depiction of a plane taking off, with the body of the plane shaped like a checkmark.">

Powerful local CI for Windows, MacOS, and Linux.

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

```bash
#!/usr/bin/env preflight

check "Lint" "bin/lint"
check "Format" "bin/format --check" --fix "bin/format"

group "Test" <<'TEST'
    check "Unit" "bin/test unit"
    check "Integration" "bin/test integration"
TEST
```

```console
$ bin/ci

==> Lint bin/lint

==> Format bin/format --check

==> Test: Unit bin/test unit

==> Test: Integration bin/test integration

==> bin/ci: Summary <==

PASS 0 Lint bin/lint (0.21s)
PASS 0 Format bin/format --check (0.09s)
PASS 0 Test (4.95s)
PASS 0   Unit bin/test unit (1.12s)
PASS 0   Integration bin/test integration (4.95s)
TOTAL (4.97s)

All checks passed successfully!
```

preflight runs the script to collect its checks, then runs them all at once and
prints each one whole, in order. Each check runs in a fresh bash with the shell
state of its `check` line. The run exits 1 if any check fails.

```bash
bin/ci --fix                 # run each fix command, one at a time
bin/ci --skips-are-failures  # a `skip "NAME" "REASON"` fails the run
bin/ci --verbose             # full output instead of a spinner
NO_COLOR=1 bin/ci            # no color, even at a terminal
preflight help               # every command and flag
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

## Remote Machines

```bash
check "Test" "bin/test" --remote mac --remote-setup "bin/setup"
```

`--remote mac` runs the check on the machine that `PREFLIGHT_REMOTE_MAC` names,
such as `you@your-mac:path/to/checkout`. preflight pushes the current branch
there, runs the setup, then runs the check. A fix made there comes back to the
working tree here. Unset, the check runs here. The far machine needs `bash`,
`git`, `tar` and `preflight`.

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
