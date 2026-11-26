// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"fmt"
	"strings"
)

const examples = `
examples:
  preflight check "Test" "bin/test"  # one check, run at once
  preflight remote mac -- bin/test  # a command, run on a far machine

  #!/usr/bin/env preflight
  check "Lint" "bin/lint"
  check "Format" "bin/format --check" --fix "bin/format"

  group "Test" <<'TEST'
      check "Unit" "bin/test unit"
      check "Integration" "bin/test integration"
  TEST

Run preflight help COMMAND for one command's usage.
Docs: https://github.com/thehale/preflight#readme
`

func help(args []string) (int, error) {
	if len(args) == 0 {
		fmt.Print(overview())
		return 0, nil
	} else if c, found := find(canonical(args[0])); found && len(args) == 1 {
		return c.call([]string{"--help"})
	} else {
		return 2, unknown(strings.Join(args, " "))
	}
}

func overview() string {
	lines := []string{"preflight help [COMMAND]"}
	for _, c := range commands {
		lines = append(lines, c.usage)
	}
	return "usage: " + strings.Join(lines, "\n       ") + "\n" + examples
}
