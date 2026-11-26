// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package remote

import (
	"errors"
	"fmt"
	"io"
	"sync"

	"github.com/thehale/preflight/internal/process"
	"github.com/thehale/preflight/internal/transcript"
)

const (
	neverRan       = 125
	lostConnection = 255
)

type Visits struct {
	steps sync.Map
}

type step struct {
	once    sync.Once
	release func()
	err     error
}

func Run(destination string, setup Setup, stop *process.Stop, work func(far Checkout) int) int {
	visits := &Visits{}
	defer visits.Leave()
	return visits.Run(destination, setup, stop, work)
}

func (v *Visits) Run(destination string, setup Setup, stop *process.Stop, work func(far Checkout) int) int {
	if far, err := Parse(destination); err == nil {
		return v.visit(far, setup, stop, work)
	} else {
		return never(err, setup.Notes)
	}
}

func (v *Visits) visit(far Checkout, setup Setup, stop *process.Stop, work func(far Checkout) int) int {
	err := steps(v.arrive(far, setup.Notes, stop), func() error { return v.setUp(far, setup, stop) })
	if err == nil {
		return far.annotate(work(far), setup.Notes)
	} else {
		return never(err, setup.Notes)
	}
}

func (v *Visits) arrive(far Checkout, notes io.Writer, stop *process.Stop) error {
	return v.once("deliver "+far.Key(), func() (func(), error) {
		release, err := far.hold(notes, stop)
		return release, steps(err, func() error { return far.deliver(notes, stop) }, stop.Err)
	})
}

func (v *Visits) setUp(far Checkout, setup Setup, stop *process.Stop) error {
	return v.once("setup "+far.Key()+" "+setup.Command, func() (func(), error) {
		return nil, steps(setup.run(far, stop), stop.Err)
	})
}

func (v *Visits) once(key string, do func() (func(), error)) error {
	stored, _ := v.steps.LoadOrStore(key, &step{})
	step := stored.(*step)
	step.once.Do(func() { step.release, step.err = do() })
	return step.err
}

func (v *Visits) Leave() {
	v.steps.Range(func(_, stored any) bool {
		if release := stored.(*step).release; release != nil {
			release()
		}
		return true
	})
}

func (c Checkout) annotate(code int, notes io.Writer) int {
	if code == lostConnection {
		_, _ = fmt.Fprintln(notes, "preflight: lost the connection to "+c.Host+", or the command exited 255")
	}
	return code
}

func steps(err error, following ...func() error) error {
	for _, step := range following {
		if err == nil {
			err = step()
		}
	}
	return err
}

func never(err error, notes io.Writer) int {
	if failure := (setupFailure{}); errors.As(err, &failure) {
		process.Complain(transcript.Show(failure.log, notes))
	}
	_, _ = fmt.Fprintln(notes, "preflight:", err)
	return neverRan
}
