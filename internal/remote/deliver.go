// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package remote

import (
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/thehale/preflight/internal/process"
)

func (c Checkout) deliver(notes io.Writer, stop *process.Stop) error {
	if hasUncommitted() {
		_, _ = fmt.Fprintf(notes, "Sending the current commit to %s. Anything not committed stays here.\n", c.URL())
	}
	prepare := c.ssh(c.prepareScript(), detached)
	prepare.Stdout, prepare.Stderr = notes, notes
	branch := currentBranch()

	return steps(explain(execute(prepare, stop), "could not open a checkout at "+c.URL()),
		func() error { return c.push(branch, notes, stop) },
		func() error { return c.checkOut(branch, notes, stop) },
	)
}

func hasUncommitted() bool {
	status, _ := exec.Command("git", "status", "--porcelain").Output()
	return len(status) > 0
}

func (c Checkout) prepareScript() string {
	git := "git -C " + c.quoted()
	dirty := git + ` rev-parse --is-inside-work-tree >/dev/null 2>&1 && [ -n "$(` + git + ` status --porcelain --untracked-files=no)" ]`
	refuse := "echo " + process.Quote(c.path()+" has uncommitted changes, so preflight leaves it alone") + " >&2 && exit 1"
	prepare := strings.Join([]string{
		"git init --quiet " + c.quoted(),
		"rm -rf " + c.quoted() + "/" + runs,
		git + " config receive.denyCurrentBranch updateInstead",
	}, " && ")
	return "if " + dirty + "; then " + refuse + "; else " + prepare + "; fi"
}
