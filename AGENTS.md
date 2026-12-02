<!--
Copyright (c) 2026 Joseph Hale
SPDX-License-Identifier: MPL-2.0
-->

# Agent instructions

`bin/setup` installs everything this repository builds with. Run it on clone,
and again whenever you want a consistent environment.

Run the full `bin/ci` before calling a change done, and `--diff` while
iterating:

```bash
bin/ci                  # every check, as remote CI runs them
bin/ci --fix            # fixes what a tool can fix on its own
bin/ci --diff           # only the checks the branch's changes could fail
bin/ci --diff=working   # the same, for changes since HEAD
bin/ci --diff=<commit>  # the same, since the merge-base with <commit>
bin/ci --diff=staged    # only what is staged, with the rest stashed meanwhile
```

`bin/scopes` holds which files could fail which checks. The pre-commit hook
runs `bin/ci --diff=staged` on this machine only, since a remote machine
receives only commits and would check the last one rather than the one being
made.

The `consistency` skill records the design choices the operator has settled.
Read it before changing anything a person using the project sees or relies on.
