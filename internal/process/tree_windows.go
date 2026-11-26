// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package process

import (
	"os"
	"os/exec"
	"unsafe"

	"golang.org/x/sys/windows"
)

type tree struct {
	job windows.Handle
}

func separate(*exec.Cmd, bool) {}

func reclaim() {}

func enclose(command *exec.Cmd) tree {
	job, err := windows.CreateJobObject(nil, nil)
	if err == nil {
		limit(job)
		adopt(job, command.Process.Pid)
	}
	return tree{job: job}
}

func limit(job windows.Handle) {
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, _ = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)))
}

func adopt(job windows.Handle, pid int) {
	process, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err == nil {
		_ = windows.AssignProcessToJobObject(job, process)
		_ = windows.CloseHandle(process)
	}
}

func (t tree) signal(os.Signal) {
	t.kill()
}

func (t tree) kill() {
	if t.job != 0 {
		_ = windows.TerminateJobObject(t.job, 1)
	}
}
