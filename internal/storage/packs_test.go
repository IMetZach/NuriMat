// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package storage

import (
	"path/filepath"
	"testing"
)

func TestReplacePack(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "nurimat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	err = db.ReplacePack("!room", "pack", []PackImage{{
		RoomID: "!room", StateKey: "pack", Shortcode: "cat", Body: "cat",
	}})
	if err != nil {
		t.Fatal(err)
	}
	err = db.ReplaceEmoteRooms([]EmoteRoom{{RoomID: "!room", StateKey: "pack"}})
	if err != nil {
		t.Fatal(err)
	}
	images, err := db.ListPackImages()
	if err != nil || len(images) != 1 || images[0].Shortcode != "cat" {
		t.Fatalf("images: %+v %v", images, err)
	}
	rooms, err := db.ListEmoteRooms()
	if err != nil || len(rooms) != 1 {
		t.Fatalf("rooms: %+v %v", rooms, err)
	}
	if err := db.ReplacePack("!room", "pack", nil); err != nil {
		t.Fatal(err)
	}
	images, err = db.ListPackImages()
	if err != nil || len(images) != 0 {
		t.Fatalf("cleared: %+v %v", images, err)
	}
}
