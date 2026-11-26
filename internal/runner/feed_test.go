// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package runner

import (
	"io"
	"testing"
)

func TestAFollowerReadsWhatWasWrittenBeforeAndAfterItStarted(t *testing.T) {
	f := newFeed()
	_, _ = f.Write([]byte("before "))
	follower := f.follow()

	go func() {
		_, _ = f.Write([]byte("after"))
		f.Close()
	}()

	read, err := io.ReadAll(follower)
	if err != nil || string(read) != "before after" {
		t.Errorf("follower read %q, %v; want everything written", read, err)
	}
}

func TestAFeedDropsWhatIsWrittenOnceClosed(t *testing.T) {
	f := newFeed()
	f.Close()
	_, _ = f.Write([]byte("late"))

	if read, _ := io.ReadAll(f.follow()); len(read) != 0 {
		t.Errorf("follower read %q from a closed feed, want nothing", read)
	}
}
