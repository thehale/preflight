// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package remote

import (
	"io"
	"os/exec"
	"strings"

	"github.com/thehale/preflight/internal/process"
)

const detachedHead = "refs/preflight/HEAD"

func currentBranch() string {
	name, _ := exec.Command("git", "symbolic-ref", "--quiet", "--short", "HEAD").Output()
	return strings.TrimSpace(string(name))
}

func (c Checkout) push(branch string, notes io.Writer, stop *process.Stop) error {
	git := exec.Command("git", append([]string{"push", "--quiet"}, c.pushed(branch)...)...)
	git.Stdout, git.Stderr = notes, notes
	c.limitPush(git)

	err := stop.Err()
	if err == nil {
		err = explain(execute(git, stop), "could not push to "+c.URL())
	}
	if err == nil && branch != "" {
		err = explain(exec.Command("git", "update-ref", c.record(branch), "HEAD").Run(), "could not record the push to "+c.URL())
	}
	return err
}

func (c Checkout) pushed(branch string) []string {
	if branch == "" {
		return []string{"--force", c.URL(), "HEAD:" + detachedHead}
	} else if lease, err := exec.Command("git", "rev-parse", "--quiet", "--verify", c.record(branch)).Output(); err == nil {
		return []string{"--force-with-lease=refs/heads/" + branch + ":" + strings.TrimSpace(string(lease)), c.URL(), "HEAD:refs/heads/" + branch}
	} else {
		return []string{c.URL(), "HEAD:refs/heads/" + branch}
	}
}

func (c Checkout) record(branch string) string {
	return "refs/preflight/" + id(c.Key()) + "/" + branch
}

func (c Checkout) checkOut(branch string, notes io.Writer, stop *process.Stop) error {
	ssh := c.ssh("git -C "+c.quoted()+" checkout --quiet "+checkedOut(branch), detached)
	ssh.Stdout, ssh.Stderr = notes, notes
	return explain(execute(ssh, stop), "could not check out the commit at "+c.URL())
}

func checkedOut(branch string) string {
	if branch == "" {
		return "--detach " + detachedHead
	} else {
		return process.Quote(branch)
	}
}
