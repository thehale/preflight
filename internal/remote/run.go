// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package remote

import (
	"os"

	"github.com/thehale/preflight/internal/process"
)

const neverRan = 125

func Run(destination string, setup Setup, stop *process.Stop, work func(far Checkout) int) int {
	if far, err := Parse(destination); err == nil {
		return far.run(setup, stop, work)
	} else {
		return never(err)
	}
}

func (c Checkout) run(setup Setup, stop *process.Stop, work func(far Checkout) int) int {
	release, err := c.hold(stop)
	defer release()

	err = steps(err,
		func() error { return c.deliver(os.Stderr, stop) },
		stop.Err,
		func() error { return setup.run(c, stop) },
		stop.Err,
	)
	if err == nil {
		return work(c)
	} else {
		return never(err)
	}
}

func steps(err error, following ...func() error) error {
	for _, step := range following {
		if err == nil {
			err = step()
		}
	}
	return err
}

func never(err error) int {
	process.Complain(err)
	return neverRan
}
