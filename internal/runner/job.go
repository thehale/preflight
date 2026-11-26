// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package runner

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/thehale/preflight/internal/collect"
	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/remote"
	"github.com/thehale/preflight/internal/run"
	"github.com/thehale/preflight/internal/terminal"
)

type job struct {
	row     run.Row
	feed    *feed
	started time.Time
	begun   chan struct{}
	done    chan struct{}
}

func newJob(row run.Row) *job {
	return &job{row: row, feed: newFeed(), begun: make(chan struct{}), done: make(chan struct{})}
}

func (j *job) run(batch batch) {
	defer close(j.done)
	defer j.feed.Close()
	entry := j.row.Base()
	j.started = time.Now()
	close(j.begun)

	if j.runs() {
		entry.Started = j.started
		entry.Result = result(j.attempt(batch), entry.Started, batch.stop)
		process.Complain(run.Save(j.row))
	}
}

func (j *job) runs() bool {
	_, isSkip := j.row.(*run.Skip)
	return !isSkip
}

func result(code int, started time.Time, stop *process.Stop) *run.Result {
	if stop.Err() == nil {
		return &run.Result{Code: code, Took: time.Since(started)}
	} else {
		return &run.Result{Code: stop.Code(), Took: time.Since(started), Stopped: true}
	}
}

func (j *job) attempt(batch batch) int {
	if batch.stop.Err() == nil {
		return j.dispatch(batch)
	} else {
		return batch.stop.Code()
	}
}

func (j *job) dispatch(batch batch) int {
	switch row := j.row.(type) {
	case *run.Group:
		return j.delegate(row, batch)
	case *run.Check:
		return j.check(row, batch)
	case *run.GoCheck:
		return j.call(batch.funcs[row.Dir], row.Log())
	default:
		return 0
	}
}

func (j *job) check(check *run.Check, batch batch) int {
	if check.Destination == "" {
		return j.capture(collect.Replay(check), check.Log(), batch.stop)
	} else {
		return batch.far.Run(check.Destination, j.setup(&check.Entry, check.Remote), batch.stop, func(far remote.Checkout) int {
			code := j.capture(far.Check(check.Detail), check.Log(), batch.stop)
			return cmp.Or(code, j.bring(far, &check.Entry, batch))
		})
	}
}

func (j *job) capture(shell *exec.Cmd, log string, stop *process.Stop) int {
	reader, startErr := stop.StartPiped(shell)
	err := errors.Join(j.record(reader, log), reader.Close())
	code := process.Wait(shell, startErr)
	stop.Release(shell)
	return j.conclude(code, err)
}

func (j *job) record(printed io.Reader, log string) error {
	file, err := os.Create(log)
	if err == nil {
		_, err = io.Copy(io.MultiWriter(file, j.feed), printed)
		return errors.Join(err, file.Close())
	} else {
		return err
	}
}

func (j *job) conclude(code int, err error) int {
	if err != nil {
		_, _ = fmt.Fprintln(j.feed, "preflight:", err)
	}
	return process.Outcome(code, err)
}

func (j *job) call(body func(in io.Reader, out io.Writer) int, log string) int {
	if body == nil {
		return j.conclude(1, errors.New("a Go check runs only in the process that declared it"))
	} else {
		return j.watch(body, log)
	}
}

func (j *job) watch(body func(in io.Reader, out io.Writer) int, log string) int {
	if file, err := os.Create(log); err == nil {
		code := body(os.Stdin, io.MultiWriter(file, j.feed))
		return j.conclude(code, file.Close())
	} else {
		return j.conclude(1, err)
	}
}

func (j *job) setup(row *run.Entry, machine run.Remote) remote.Setup {
	log := func() (*os.File, error) { return os.Create(row.SetupLog()) }
	return remote.Setup{Command: machine.Setup, Log: log, Notes: j.feed}
}

func (j *job) delegate(group *run.Group, batch batch) int {
	display := terminal.Of(batch.settings.Dir)
	stub := run.NewStub(batch.settings, group, display.Columns, display.Color)

	return batch.far.Run(group.Destination, j.setup(&group.Entry, group.Remote), batch.stop, func(far remote.Checkout) int {
		code := j.conclude(j.capture(far.Join(stub), group.Log(), batch.stop), far.Fetch(stub, group.Dir, j.feed, batch.stop))
		return cmp.Or(code, j.bring(far, &group.Entry, batch))
	})
}

func (j *job) bring(far remote.Checkout, row *run.Entry, batch batch) int {
	if batch.settings.Fix {
		return j.conclude(0, far.Bring(row.Patch(), j.feed, batch.stop))
	} else {
		return 0
	}
}
