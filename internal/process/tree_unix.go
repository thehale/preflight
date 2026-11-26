// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

//go:build !windows

package process

import (
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"golang.org/x/sys/unix"
)

type tree struct {
	group int
}

func separate(command *exec.Cmd, front bool) {
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Foreground: front, Ctty: 0}
}

func reclaim() {
	signal.Ignore(syscall.SIGTTOU)
	_ = unix.IoctlSetPointerInt(int(os.Stdin.Fd()), unix.TIOCSPGRP, syscall.Getpgrp())
	signal.Reset(syscall.SIGTTOU)
}

func enclose(command *exec.Cmd) tree {
	return tree{group: command.Process.Pid}
}

func (t tree) signal(received os.Signal) {
	if number, ok := received.(syscall.Signal); ok {
		_ = syscall.Kill(-t.group, number)
	}
}

func (t tree) kill() {
	_ = syscall.Kill(-t.group, syscall.SIGKILL)
}
