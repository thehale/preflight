// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package remote

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/thehale/preflight/internal/process"
)

func (c Checkout) hold(notes io.Writer, stop *process.Stop) (func(), error) {
	file, err := lockFile(c.Key())
	if err == nil {
		return func() { _ = file.Close() }, lock(file, func() { c.waiting(notes) }, stop)
	} else {
		return func() {}, err
	}
}

func (c Checkout) waiting(notes io.Writer) {
	_, _ = fmt.Fprintln(notes, "Waiting for another run to finish with", c.URL())
}

func lockFile(key string) (*os.File, error) {
	cache, err := os.UserCacheDir()
	dir := filepath.Join(cache, "preflight")

	if err == nil {
		err = os.MkdirAll(dir, 0o700)
	}
	if err == nil {
		return os.OpenFile(filepath.Join(dir, "remote-"+id(key)+".lock"), os.O_CREATE|os.O_RDWR, 0o600)
	} else {
		return nil, err
	}
}

func id(key string) string {
	digest := sha256.Sum256([]byte(key))
	return hex.EncodeToString(digest[:8])
}

func lock(file *os.File, waiting func(), stop *process.Stop) error {
	if try(file) == nil {
		return nil
	} else {
		waiting()
		return retry(file, stop)
	}
}

func retry(file *os.File, stop *process.Stop) error {
	err := stop.Err()
	for err == nil && try(file) != nil {
		time.Sleep(200 * time.Millisecond)
		err = stop.Err()
	}
	return err
}
