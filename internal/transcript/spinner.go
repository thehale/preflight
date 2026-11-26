// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package transcript

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/thehale/preflight/internal/report"
	"github.com/thehale/preflight/internal/terminal"
)

var frames = []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")

const clearLine = "\r\033[K"

func Spin(in io.Reader, log io.Writer, display terminal.Display, status func() string) error {
	spinner := &spinner{display: display, status: status}
	stop := spinner.start()
	_, err := io.Copy(io.MultiWriter(log, &spinner.tail), in)
	stop()
	return err
}

type spinner struct {
	display terminal.Display
	status  func() string
	tail    tail
}

func (s *spinner) start() func() {
	done := make(chan struct{})
	var drawing sync.WaitGroup
	drawing.Go(func() { s.draw(done) })

	return func() {
		close(done)
		drawing.Wait()
		s.display.Print(clearLine)
	}
}

func (s *spinner) draw(done chan struct{}) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for frame := 0; ; frame++ {
		select {
		case <-done:
			return
		case <-ticker.C:
			s.display.Print(clearLine + s.line(frame))
		}
	}
}

func (s *spinner) line(frame int) string {
	parts := slices.DeleteFunc([]string{s.status(), s.tail.String()}, func(part string) bool { return part == "" })
	shown := fmt.Sprintf("%c %s", frames[frame%len(frames)], strings.Join(parts, " · "))
	return report.FittedNote(s.display.Columns, shown)
}

type tail struct {
	mutex    sync.Mutex
	current  []byte
	complete []byte
}

var escapes = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]|[\x00-\x1f\x{7f}-\x{9f}]`)

func (t *tail) String() string {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	shown := t.complete
	if len(t.current) > 0 {
		shown = t.current
	}
	return escapes.ReplaceAllString(string(shown), "")
}

func (t *tail) Write(chunk []byte) (int, error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	for _, b := range chunk {
		t.take(b)
	}
	return len(chunk), nil
}

func (t *tail) take(b byte) {
	switch {
	case b != '\n' && b != '\r':
		t.current = append(t.current, b)[max(0, len(t.current)+1-4096):]
	case len(t.current) > 0:
		t.complete, t.current = t.current, nil
	}
}
