// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package storage

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestDatabaseFileMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nurimat.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode: %o", info.Mode().Perm())
	}
}

func TestUpgradeClearsSyncToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nurimat.db")
	sq, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = sq.Exec(`
CREATE TABLE session (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  homeserver TEXT NOT NULL DEFAULT '',
  user_id TEXT NOT NULL DEFAULT '',
  device_id TEXT NOT NULL DEFAULT '',
  access_token TEXT NOT NULL DEFAULT '',
  sync_token TEXT NOT NULL DEFAULT '',
  filter_id TEXT NOT NULL DEFAULT ''
);
INSERT INTO session (id, sync_token) VALUES (1, 's123');
CREATE TABLE rooms (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  last_activity INTEGER NOT NULL DEFAULT 0,
  direct INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE members (
  room_id TEXT NOT NULL,
  user_id TEXT NOT NULL,
  display_name TEXT NOT NULL DEFAULT '',
  membership TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (room_id, user_id)
);
CREATE TABLE messages (
  room_id TEXT NOT NULL,
  event_id TEXT NOT NULL,
  sender TEXT NOT NULL,
  body TEXT NOT NULL,
  msgtype TEXT NOT NULL,
  timestamp INTEGER NOT NULL,
  PRIMARY KEY (room_id, event_id)
);`)
	if err != nil {
		t.Fatal(err)
	}
	if err := sq.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	sess, err := db.Session()
	if err != nil {
		t.Fatal(err)
	}
	if sess.SyncToken != "" {
		t.Fatalf("sync token kept: %q", sess.SyncToken)
	}
	if err := db.SetSpace("!space:example.org"); err != nil {
		t.Fatal(err)
	}
	rooms, err := db.ListRooms()
	if err != nil {
		t.Fatal(err)
	}
	if len(rooms) != 1 || !rooms[0].Space {
		t.Fatalf("rooms: %+v", rooms)
	}
}
