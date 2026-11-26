// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package remote

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/thehale/preflight/internal/process"
)

func (c Checkout) Bring(patch string, notes io.Writer, stop *process.Stop) error {
	return steps(c.take(patch, notes, stop), func() error { return c.apply(patch, notes, stop) })
}

func (c Checkout) take(patch string, notes io.Writer, stop *process.Stop) error {
	file, err := os.Create(patch)
	if err == nil {
		ssh := c.ssh(c.takeScript(), detached)
		ssh.Stdout, ssh.Stderr = file, notes
		return errors.Join(explain(execute(ssh, stop), "could not take the fixes from "+c.URL()), file.Close())
	} else {
		return err
	}
}

func (c Checkout) takeScript() string {
	git := "git -C " + c.quoted()
	return strings.Join([]string{
		git + " add --all --intent-to-add",
		git + " -c diff.noprefix=false -c diff.mnemonicPrefix=false diff --binary --no-color --no-ext-diff HEAD",
		git + " reset --hard --quiet",
	}, " && ")
}

func (c Checkout) apply(patch string, notes io.Writer, stop *process.Stop) error {
	if stat, err := os.Stat(patch); err != nil || stat.Size() == 0 {
		return err
	} else {
		git := exec.Command("git", "apply", "--whitespace=nowarn", patch)
		git.Dir, git.Stdout, git.Stderr = toplevel(), notes, notes
		return explain(execute(git, stop), "the fixes from "+c.URL()+" do not apply here, so the working tree is as it was and they are in "+patch)
	}
}

func toplevel() string {
	path, _ := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	return strings.TrimSpace(string(path))
}
