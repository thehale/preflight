// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package remote

import (
	"archive/tar"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestExtractTakesOnlyRows(t *testing.T) {
	into := t.TempDir()
	archive := archived(t, []tar.Header{
		{Name: "./", Typeflag: tar.TypeDir},
		{Name: "./row.json", Typeflag: tar.TypeReg},
		{Name: "./claimed/", Typeflag: tar.TypeDir},
		{Name: "./001-far/", Typeflag: tar.TypeDir},
		{Name: "./001-far/log", Typeflag: tar.TypeReg},
		{Name: "./001-far/../../escaped", Typeflag: tar.TypeReg},
		{Name: "/002-absolute", Typeflag: tar.TypeReg},
		{Name: "./003-link", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"},
	})

	if err := extract(tar.NewReader(archive), into); err != nil {
		t.Fatal(err)
	}
	if got := tree(t, into); !slices.Equal(got, []string{"001-far", "001-far/log"}) {
		t.Errorf("extracted %q, want only the row and its log", got)
	}
}

func archived(t *testing.T, headers []tar.Header) *bytes.Buffer {
	t.Helper()
	var archive bytes.Buffer
	writer := tar.NewWriter(&archive)
	for _, header := range headers {
		if err := writer.WriteHeader(&header); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return &archive
}

func tree(t *testing.T, root string) []string {
	t.Helper()
	found := []string{}
	err := filepath.WalkDir(root, func(path string, _ os.DirEntry, err error) error {
		relative, _ := filepath.Rel(root, path)
		if relative != "." {
			found = append(found, filepath.ToSlash(relative))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestAFailedExtractionStopsTheSender(t *testing.T) {
	sender := exec.Command("sh", "-c", "printf 'not an archive'; head -c 8000000 /dev/zero")
	archive, _ := sender.StdoutPipe()
	if err := sender.Start(); err != nil {
		t.Fatal(err)
	}

	finished := make(chan error, 1)
	go func() { finished <- reap(sender, extract(tar.NewReader(archive), t.TempDir())) }()

	select {
	case err := <-finished:
		if err == nil {
			t.Error("a broken archive extracted without an error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("preflight waited for a sender it had stopped reading")
	}
}
