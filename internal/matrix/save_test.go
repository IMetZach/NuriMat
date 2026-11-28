// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IMetZach/NuriMat/internal/storage"
)

func TestResolveDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	got, err := ResolveDir("")
	if err != nil || got != filepath.Join(home, "NuriNet", "NuriMat") {
		t.Fatalf("default: %q %v", got, err)
	}
	got, err = ResolveDir("~/saved")
	if err != nil || got != filepath.Join(home, "saved") {
		t.Fatalf("tilde: %q %v", got, err)
	}
	abs := filepath.Join(home, "elsewhere")
	got, err = ResolveDir(abs)
	if err != nil || got != abs {
		t.Fatalf("absolute: %q %v", got, err)
	}
}

func TestSaveMessageFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	db, err := storage.Open(filepath.Join(home, "nurimat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	c := New(db, nil, "nurimat")
	grab := filepath.Join(home, "grab")
	c.UseSaveDirs(grab, "")
	msg := storage.Message{
		RoomID:    "!room:example.org",
		EventID:   "$abc:example.org",
		Sender:    "@ada:example.org",
		Body:      "hello",
		Timestamp: 1764266400000,
	}
	path, err := c.SaveMessage(msg)
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(grab, "$abc:example.org.txt") {
		t.Fatalf("path: %s", path)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode: %o", info.Mode().Perm())
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, "From: @ada:example.org\n") || !strings.Contains(text, "Event: $abc:example.org\n") || !strings.HasSuffix(text, "hello\n") {
		t.Fatalf("body:\n%s", text)
	}
	if _, err := MessageFileName("$bad/id"); err == nil {
		t.Fatal("slash should not be a file name")
	}
}
