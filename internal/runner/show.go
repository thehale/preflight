// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package runner

import (
	"fmt"
	"io"
	"os"

	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/report"
	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/terminal"
	"github.com/thehale/preflight/internal/transcript"
)

func show(jobs []*job, display terminal.Display, stop *process.Stop) {
	go cut(jobs, stop)
	for _, job := range jobs {
		if stop.Err() == nil {
			job.show(display, func() string { return progress(jobs, job) })
		}
	}
	for _, job := range jobs {
		<-job.done
	}
}

func cut(jobs []*job, stop *process.Stop) {
	<-stop.Caught()
	for _, job := range jobs {
		job.feed.Close()
	}
}

func (j *job) show(display terminal.Display, status func() string) {
	display.Print(report.Heading(j.row))
	switch row := j.row.(type) {
	case *run.Skip:
		fmt.Println(row.Detail)
	case *run.Group:
		j.showAll()
	default:
		j.showCheck(display, status)
	}
}

func (j *job) showCheck(display terminal.Display, status func() string) {
	if display.Live() {
		process.Complain(transcript.Spin(j.feed.follow(), io.Discard, display, status))
		j.showFailure()
	} else {
		j.showAll()
	}
}

func (j *job) showFailure() {
	<-j.done
	if j.row.Status() == run.Failed {
		_, _ = io.Copy(os.Stdout, j.feed.follow())
	}
}

func (j *job) showAll() {
	_, _ = io.Copy(os.Stdout, j.feed.follow())
	<-j.done
}
