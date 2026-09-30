// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package transcript

import "testing"

func TestTailShowsTheLatestLineWithoutEscapes(t *testing.T) {
	cases := []struct {
		name, written, shown string
	}{
		{"finished lines", "one\ntwo\n", "two"},
		{"a line still being written", "one\ntw", "tw"},
		{"a progress bar", "10%\r20%\r", "20%"},
		{"colored output", "\x1b[31mred\x1b[0m\n", "red"},
		{"control characters", "a\x07b\u009bc\x7f\n", "abc"},
		{"blank lines after text", "text\n\n\n", "text"},
	}

	for _, c := range cases {
		tail := &tail{}
		_, _ = tail.Write([]byte(c.written))
		if shown := tail.String(); shown != c.shown {
			t.Errorf("%s: tail shows %q, want %q", c.name, shown, c.shown)
		}
	}
}
