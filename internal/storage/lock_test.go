// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package storage

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestStateDirIsDatabasePath(t *testing.T) {
	dir := t.TempDir()
	t.Cleanup(func() { UseDirs("", "") })
	UseDirs(dir, filepath.Join(dir, "cache"))
	if DBPath() != filepath.Join(dir, "nurimat.db") {
		t.Fatalf("db path: %s", DBPath())
	}
	if LogPath() != filepath.Join(dir, "nurimat.log") {
		t.Fatalf("log path: %s", LogPath())
	}
	if CacheDir() != filepath.Join(dir, "cache") {
		t.Fatalf("cache: %s", CacheDir())
	}
}

func TestLockIsExclusive(t *testing.T) {
	dir := t.TempDir()
	unlock, err := Lock(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(unlock)
	_, err = Lock(dir)
	if err == nil {
		t.Fatal("second lock succeeded")
	}
	if !strings.Contains(err.Error(), dir) {
		t.Fatalf("error %q does not name %s", err, dir)
	}
}
