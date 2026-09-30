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

const (
	marker = ".git/preflight"
	runs   = marker + "/runs"
)

func (c Checkout) deliver(notes io.Writer, stop *process.Stop) error {
	if hasUncommitted() {
		_, _ = fmt.Fprintf(notes, "Sending the current commit to %s. Anything not committed stays here.\n", c.URL())
	}
	ssh := c.ssh(c.prepareScript(), detached)
	ssh.Stdout, ssh.Stderr = notes, notes

	if err := explain(execute(ssh, stop), "could not open a checkout at "+c.URL()); err == nil {
		return c.push(notes, stop)
	} else {
		return err
	}
}

func hasUncommitted() bool {
	status, _ := exec.Command("git", "status", "--porcelain").Output()
	return len(status) > 0
}

func (c Checkout) prepareScript() string {
	git := "git -C " + c.quoted()
	return strings.Join([]string{
		"git init --quiet " + c.quoted(),
		"rm -rf " + c.quoted() + "/" + runs,
		git + " symbolic-ref HEAD refs/heads/preflight",
		git + " config receive.denyCurrentBranch updateInstead",
		"{ ! " + git + " rev-parse --quiet --verify HEAD >/dev/null || " + git + " reset --quiet --hard; }",
	}, " && ")
}

func (c Checkout) push(notes io.Writer, stop *process.Stop) error {
	git := exec.Command("git", "push", "--quiet", "--force", c.URL(), "HEAD:refs/heads/preflight")
	git.Stdout, git.Stderr = notes, notes

	if err := stop.Err(); err == nil {
		return explain(execute(git, stop), "could not push to "+c.URL())
	} else {
		return err
	}
}
