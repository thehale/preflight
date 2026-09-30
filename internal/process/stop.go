// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package process

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type Stop struct {
	signals  chan os.Signal
	mutex    sync.Mutex
	received os.Signal
	command  *exec.Cmd
	caught   chan struct{}
}

func Listen() *Stop {
	stop := &Stop{signals: make(chan os.Signal, 4), caught: make(chan struct{})}
	signal.Notify(stop.signals, os.Interrupt, syscall.SIGTERM)
	go stop.listen()
	return stop
}

func (s *Stop) listen() {
	for received := range s.signals {
		s.handle(received)
	}
}

func (s *Stop) handle(received os.Signal) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.record(received)
	s.forward(received)
}

func (s *Stop) record(received os.Signal) {
	first := s.received == nil
	s.received = received
	if first {
		close(s.caught)
	}
}

func (s *Stop) forward(received os.Signal) {
	if received == syscall.SIGTERM && s.command != nil {
		_ = s.command.Process.Signal(received)
	}
}

func (s *Stop) Start(command *exec.Cmd) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if err := s.errLocked(); err == nil {
		if err := command.Start(); err == nil {
			s.command = command
			return nil
		} else {
			return err
		}
	} else {
		return err
	}
}

func (s *Stop) errLocked() error {
	if s.received == nil {
		return nil
	} else {
		return errors.New("stopped by " + s.received.String())
	}
}

func (s *Stop) Err() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.errLocked()
}

func (s *Stop) Rethrow() {
	if s.childStopped() {
		s.await()
	}
	if received := s.signal(); received != 0 {
		die(received)
	}
}

func (s *Stop) childStopped() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.command != nil && s.command.ProcessState != nil && stopped(code(s.command.ProcessState))
}

func stopped(exitCode int) bool {
	return exitCode == 130 || exitCode == 143
}

func (s *Stop) await() {
	select {
	case <-s.caught:
	case <-time.After(time.Second):
	}
}

func (s *Stop) signal() syscall.Signal {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	received, _ := s.received.(syscall.Signal)
	return received
}

func die(received syscall.Signal) {
	signal.Reset(received)
	self, _ := os.FindProcess(os.Getpid())
	if self.Signal(received) == nil {
		time.Sleep(time.Second)
	}
	os.Exit(128 + int(received))
}
