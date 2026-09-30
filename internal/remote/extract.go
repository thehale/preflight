// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package remote

import (
	"archive/tar"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
)

var numbered = regexp.MustCompile(`^[0-9]+-`)

func extract(entries *tar.Reader, into string) error {
	header, err := entries.Next()
	for err == nil {
		err = place(entries, header, into)
		header, err = next(entries, err)
	}

	if errors.Is(err, io.EOF) {
		return nil
	} else {
		return err
	}
}

func place(entries *tar.Reader, header *tar.Header, into string) error {
	name := path.Clean(header.Name)
	target := filepath.Join(into, filepath.FromSlash(name))

	switch {
	case !numbered.MatchString(name) || !filepath.IsLocal(name):
		return nil
	case header.Typeflag == tar.TypeDir:
		return os.MkdirAll(target, 0o700)
	case header.Typeflag == tar.TypeReg:
		return write(entries, target)
	default:
		return nil
	}
}

func write(entries *tar.Reader, target string) error {
	file, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err == nil {
		_, err = io.Copy(file, entries)
		return errors.Join(err, file.Close())
	} else {
		return err
	}
}

func next(entries *tar.Reader, placeErr error) (*tar.Header, error) {
	if placeErr == nil {
		return entries.Next()
	} else {
		return nil, placeErr
	}
}
