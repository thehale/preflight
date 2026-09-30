// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package remote

import (
	"errors"
	"net/url"
	"path"
	"strings"

	"github.com/thehale/preflight/internal/process"
)

type Checkout struct {
	Host, Port, Path string
}

func Parse(destination string) (Checkout, error) {
	if strings.HasPrefix(destination, "ssh://") {
		return parsed(destination)
	} else if host, path, found := strings.Cut(destination, ":"); found && host != "" && path != "" && !isOption(host) {
		return Checkout{Host: host, Path: path}, nil
	} else {
		return Checkout{}, errors.New("name a checkout on the far side, as host:path or ssh://host/path: " + destination)
	}
}

func isOption(host string) bool {
	return strings.HasPrefix(host, "-")
}

func parsed(destination string) (Checkout, error) {
	address, err := url.Parse(destination)
	if err == nil && address.Hostname() != "" && !isOption(address.Hostname()) && len(address.Path) > 1 {
		host := strings.TrimPrefix(address.User.String()+"@"+address.Hostname(), "@")
		return Checkout{Host: host, Port: address.Port(), Path: strings.TrimPrefix(address.Path, "/~/")}, nil
	} else {
		return Checkout{}, errors.Join(err, errors.New("name a checkout on the far side, as ssh://host/path: "+destination))
	}
}

func (c Checkout) Key() string {
	return c.Host + " " + c.Port + " " + path.Clean(c.path())
}

func (c Checkout) URL() string {
	if c.Port == "" {
		return c.Host + ":" + c.Path
	} else if path.IsAbs(c.Path) {
		return "ssh://" + c.Host + ":" + c.Port + c.Path
	} else {
		return "ssh://" + c.Host + ":" + c.Port + "/~/" + c.Path
	}
}

func (c Checkout) quoted() string {
	return process.Quote(c.path())
}

func (c Checkout) path() string {
	return strings.TrimPrefix(c.Path, "~/")
}
