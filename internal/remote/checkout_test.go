// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package remote_test

import (
	"testing"

	"github.com/thehale/preflight/internal/remote"
)

func TestParse(t *testing.T) {
	cases := []struct {
		destination string
		want        remote.Checkout
	}{
		{"you@mac:template-dev", remote.Checkout{Host: "you@mac", Path: "template-dev"}},
		{"localhost:/tmp/far", remote.Checkout{Host: "localhost", Path: "/tmp/far"}},
		{"ssh://you@mac/srv/template", remote.Checkout{Host: "you@mac", Path: "/srv/template"}},
		{"ssh://mac:2222/~/template", remote.Checkout{Host: "mac", Port: "2222", Path: "template"}},
	}

	for _, c := range cases {
		if got, err := remote.Parse(c.destination); err != nil || got != c.want {
			t.Errorf("Parse(%q) = %+v, %v; want %+v", c.destination, got, err, c.want)
		}
	}
}

func TestURLNamesTheCheckoutForGit(t *testing.T) {
	cases := []struct{ destination, want string }{
		{"you@mac:template-dev", "you@mac:template-dev"},
		{"ssh://you@mac/srv/template", "you@mac:/srv/template"},
		{"ssh://mac:2222/~/template", "ssh://mac:2222/~/template"},
		{"ssh://mac:2222/srv/template", "ssh://mac:2222/srv/template"},
	}

	for _, c := range cases {
		if far, _ := remote.Parse(c.destination); far.URL() != c.want {
			t.Errorf("Parse(%q).URL() = %q, want %q", c.destination, far.URL(), c.want)
		}
	}
}

func TestParseWantsACheckout(t *testing.T) {
	for _, destination := range []string{"you@mac", "mac:", "ssh://mac", "ssh://mac/", "--receive-pack=cmd:path", "ssh://-oProxyCommand=cmd/path"} {
		if _, err := remote.Parse(destination); err == nil {
			t.Errorf("Parse(%q) found a checkout", destination)
		}
	}
}

func TestKeyNamesOneCheckoutOneWay(t *testing.T) {
	want := remote.Checkout{Host: "localhost", Path: "/tmp/far"}.Key()
	for _, path := range []string{"/tmp/far/.", "/tmp/far/", "/tmp/elsewhere/../far"} {
		if got := (remote.Checkout{Host: "localhost", Path: path}).Key(); got != want {
			t.Errorf("Key for %q = %q, want %q", path, got, want)
		}
	}
}
