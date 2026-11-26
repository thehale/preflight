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

	"github.com/thehale/preflight/internal/terminal"
)

type Stop struct {
	signals  chan os.Signal
	mutex    sync.Mutex
	received os.Signal
	command  *exec.Cmd
	grouping grouping
	front    *exec.Cmd
	trees    []tree
	caught   chan struct{}
	grace    time.Duration
}

type grouping int

const (
	here grouping = iota
	apart
	inTurn
)

func Listen() *Stop {
	return listen(here)
}

func ListenApart() *Stop {
	return listen(apart)
}

func ListenInTurn() *Stop {
	return listen(inTurn)
}

func listen(grouping grouping) *Stop {
	stop := &Stop{signals: make(chan os.Signal, 4), grouping: grouping, caught: make(chan struct{}), grace: time.Second}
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
	first := s.received == nil
	s.received = received
	s.forward(received)
	if first {
		close(s.caught)
		go s.reap()
	}
}

func (s *Stop) forward(received os.Signal) {
	for _, tree := range s.trees {
		tree.signal(received)
	}
	if received == syscall.SIGTERM && s.command != nil {
		_ = s.command.Process.Signal(received)
	}
}

func (s *Stop) reap() {
	time.Sleep(s.grace)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for _, tree := range s.trees {
		tree.kill()
	}
}

func (s *Stop) StartPiped(command *exec.Cmd) (*os.File, error) {
	reader, writer, _ := os.Pipe()
	command.Stdout, command.Stderr = writer, writer
	err := s.Start(command)
	_ = writer.Close()
	return reader, err
}

func (s *Stop) Start(command *exec.Cmd) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if err := s.errLocked(); err != nil {
		return err
	} else if s.grouping == here {
		return s.startHere(command)
	} else {
		return s.startApart(command)
	}
}

func (s *Stop) startApart(command *exec.Cmd) error {
	front := s.seat(command)
	separate(command, front)
	err := command.Start()
	if err == nil {
		s.track(command, front)
	}
	return err
}

func (s *Stop) seat(command *exec.Cmd) bool {
	terminal := command.Stdin == os.Stdin && terminal.IsTerminal(os.Stdin)
	if terminal && s.grouping == apart {
		command.Stdin = nil
	}
	return terminal && s.grouping == inTurn
}

func (s *Stop) track(command *exec.Cmd, front bool) {
	s.trees = append(s.trees, enclose(command))
	if front {
		s.front = command
	}
}

func (s *Stop) Release(command *exec.Cmd) {
	if s.takeBack(command) && interrupted(command.ProcessState) {
		s.handle(os.Interrupt)
	}
}

func (s *Stop) takeBack(command *exec.Cmd) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.front == command && command != nil {
		s.front = nil
		reclaim()
		return true
	} else {
		return false
	}
}

func interrupted(state *os.ProcessState) bool {
	return state != nil && code(state) == 128+int(syscall.SIGINT)
}

func (s *Stop) startHere(command *exec.Cmd) error {
	err := command.Start()
	if err == nil {
		s.command = command
	}
	return err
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

func (s *Stop) Caught() <-chan struct{} {
	return s.caught
}

func (s *Stop) Code() int {
	return 128 + int(s.signal())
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
	case <-time.After(s.grace):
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
