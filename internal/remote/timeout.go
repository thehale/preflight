// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package remote

import (
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/thehale/preflight/internal/process"
)

var timeouts = []struct {
	setting, unset string
	options        []string
}{
	{"connecttimeout", "none", []string{"-o", "ConnectTimeout=15"}},
	{"serveraliveinterval", "0", []string{"-o", "ServerAliveInterval=15", "-o", "ServerAliveCountMax=4"}},
}

var chosenTimeouts sync.Map

func (c Checkout) timeouts() []string {
	choose, _ := chosenTimeouts.LoadOrStore(c.Host+" "+c.Port, sync.OnceValue(c.chooseTimeouts))
	return choose.(func() []string)()
}

func (c Checkout) limitPush(git *exec.Cmd) {
	if pushesWithPlainSSH() {
		git.Env = append(os.Environ(), "GIT_SSH_COMMAND=ssh "+process.Quote(c.timeouts()...))
	}
}

func pushesWithPlainSSH() bool {
	configured, _ := exec.Command("git", "config", "core.sshCommand").Output()
	return os.Getenv("GIT_SSH_COMMAND") == "" && os.Getenv("GIT_SSH") == "" && len(configured) == 0
}

func (c Checkout) chooseTimeouts() []string {
	config := c.config()
	chosen := []string{}
	for _, timeout := range timeouts {
		if value, found := config[timeout.setting]; !found || value == timeout.unset {
			chosen = append(chosen, timeout.options...)
		}
	}
	return chosen
}

func (c Checkout) config() map[string]string {
	printed, _ := exec.Command("ssh", append(c.port(), "-G", "--", c.Host)...).Output()
	config := map[string]string{}
	for line := range strings.Lines(string(printed)) {
		setting, value, _ := strings.Cut(strings.TrimSpace(line), " ")
		config[setting] = value
	}
	return config
}
