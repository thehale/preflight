// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package remote

import (
	"archive/tar"
	"errors"
	"io"
	"os/exec"
	"strings"

	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/run"
)

const runs = ".git/preflight/runs"

func (c Checkout) Join(stub run.Stub) *exec.Cmd {
	return c.ssh(c.joinScript(stub), detached)
}

func (c Checkout) joinScript(stub run.Stub) string {
	dir := stubDir(stub)
	name, settings := stub.Settings()
	return strings.Join([]string{
		mise + "; cd " + c.quoted(),
		"mkdir -p " + dir,
		"printf %s " + process.Quote(settings) + " >" + dir + "/" + name,
		"PREFLIGHT_REMOTE=0 exec preflight __far \"$PWD/" + dir + "\" " + process.Quote(stub.Command),
	}, " && ")
}

func stubDir(stub run.Stub) string {
	return runs + "/" + stub.ID
}

func (c Checkout) Fetch(stub run.Stub, into string, notes io.Writer, stop *process.Stop) error {
	ssh := c.ssh(c.fetchScript(stub), detached)
	ssh.Stderr = notes
	archive, err := ssh.StdoutPipe()

	if err == nil {
		err = stop.Err()
	}
	if err == nil {
		err = stop.Start(ssh)
	}
	if err == nil {
		return reap(ssh, extract(tar.NewReader(archive), into))
	} else {
		return err
	}
}

func (c Checkout) fetchScript(stub run.Stub) string {
	dir := stubDir(stub)
	return "cd " + c.quoted() + " && { [ ! -d " + dir + " ] || tar -cf - -C " + dir + " .; } && rm -rf " + dir
}

func reap(sender *exec.Cmd, extractErr error) error {
	if extractErr != nil {
		_ = sender.Process.Kill()
	}
	return errors.Join(extractErr, sender.Wait())
}
