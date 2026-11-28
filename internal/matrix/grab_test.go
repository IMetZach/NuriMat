// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/IMetZach/NuriMat/internal/storage"
)

func TestExtractURLs(t *testing.T) {
	got := ExtractURLs("see https://example.org/a, and http://example.org/b).")
	if len(got) != 2 || got[0] != "https://example.org/a" || got[1] != "http://example.org/b" {
		t.Fatalf("urls: %#v", got)
	}
	if ExtractURLs("[encrypted]") != nil {
		t.Fatal("placeholder should not yield a url")
	}
}

func TestChooseStemCollision(t *testing.T) {
	owned := map[string]string{"General": "!other:example.org"}
	got := ChooseStem("General", "!room:example.org", owned, func(string) bool { return false })
	if got == "General" || got == "" {
		t.Fatalf("stem: %q", got)
	}
	again := ChooseStem("General", "!room:example.org", map[string]string{got: "!room:example.org"}, nil)
	if again != got {
		t.Fatalf("owned stem changed: %q", again)
	}
}

func TestGrabbingOverride(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.Open(filepath.Join(dir, "nurimat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	c := New(db, nil, "nurimat")
	c.UseURLGrabber(false)
	room := storage.Room{ID: "!room:example.org", Name: "General"}
	if c.Grabbing(room) {
		t.Fatal("default off")
	}
	if _, err := c.ToggleURLGrab(room); err != nil {
		t.Fatal(err)
	}
	if !c.Grabbing(room) {
		t.Fatal("explicit on should beat the default")
	}
	c.UseURLGrabber(true)
	if _, err := c.ToggleURLGrab(room); err != nil {
		t.Fatal(err)
	}
	if c.Grabbing(room) {
		t.Fatal("explicit off should beat a default of on")
	}
	if c.Grabbing(storage.Room{ID: "!space:example.org", Space: true}) {
		t.Fatal("a space is not grabbed")
	}
}

func TestAppendNewURLs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir, err := GrabDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "General.txt")
	if err := appendNewURLs(path, []string{"https://example.org/a"}); err != nil {
		t.Fatal(err)
	}
	if err := appendNewURLs(path, []string{"https://example.org/a", "https://example.org/b"}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "https://example.org/a\nhttps://example.org/b\n" {
		t.Fatalf("file: %q", raw)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode: %o", info.Mode().Perm())
	}
}

func TestSwitchableRoomsSkipsSpaces(t *testing.T) {
	rooms := []storage.Room{
		{ID: "!space", Name: "Engineering", Space: true},
		{ID: "!chan", Name: "General"},
		{ID: "!dm", Name: "Ada", Direct: true},
	}
	got := SwitchableRooms(rooms)
	if len(got) != 2 || got[0].ID != "!chan" || got[1].ID != "!dm" {
		t.Fatalf("switcher: %+v", got)
	}
}
