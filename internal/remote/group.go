// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package remote

import (
	"archive/tar"
	"errors"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/run"
)

const runs = ".git/preflight/runs"

func (c Checkout) Join(stub run.Stub) *exec.Cmd {
	return c.ssh(c.joinScript(stub), piped)
}

func (c Checkout) joinScript(stub run.Stub) string {
	dir := stubDir(stub)
	files := stub.Files()
	lines := []string{mise + "; cd " + c.quoted(), "mkdir -p " + dir + "/" + run.StubGroup}

	for _, name := range slices.Sorted(maps.Keys(files)) {
		lines = append(lines, "printf %s "+process.Quote(files[name])+" >"+dir+"/"+name)
	}
	return strings.Join(append(lines,
		`export PREFLIGHT_SESSION="$PWD/`+dir+`" PREFLIGHT_GROUP=`+process.Quote(stub.Group.Token)+" PREFLIGHT_REMOTE=0",
		"exec bash -o pipefail -c "+process.Quote(stub.Group.Detail),
	), " && ")
}

func stubDir(stub run.Stub) string {
	return runs + "/" + stub.ID
}

func (c Checkout) Fetch(stub run.Stub, into string, stop *process.Stop) error {
	ssh := c.ssh(c.fetchScript(stub), detached)
	ssh.Stderr = os.Stderr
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
	return "cd " + c.quoted() + " && { [ ! -d " + dir + "/" + run.StubGroup + " ] || tar -cf - -C " + dir + "/" + run.StubGroup + " .; } && rm -rf " + dir
}

func reap(sender *exec.Cmd, extractErr error) error {
	if extractErr != nil {
		_ = sender.Process.Kill()
	}
	return errors.Join(extractErr, sender.Wait())
}
