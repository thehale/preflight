// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package runner

import (
	"io"
	"sync"
)

type feed struct {
	mutex  sync.Mutex
	grown  sync.Cond
	data   []byte
	closed bool
}

func newFeed() *feed {
	f := &feed{}
	f.grown.L = &f.mutex
	return f
}

func (f *feed) Write(chunk []byte) (int, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if !f.closed {
		f.data = append(f.data, chunk...)
		f.grown.Broadcast()
	}
	return len(chunk), nil
}

func (f *feed) Close() {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.closed = true
	f.grown.Broadcast()
}

func (f *feed) follow() io.Reader {
	return &follower{feed: f}
}

type follower struct {
	feed *feed
	read int
}

func (r *follower) Read(into []byte) (int, error) {
	f := r.feed
	f.mutex.Lock()
	defer f.mutex.Unlock()

	for r.read == len(f.data) && !f.closed {
		f.grown.Wait()
	}
	n := copy(into, f.data[r.read:])
	r.read += n
	if n == 0 {
		return 0, io.EOF
	} else {
		return n, nil
	}
}
