// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package storage

import "database/sql"

// RoomTag is one m.tag entry for a room.
type RoomTag struct {
	RoomID string
	Tag    string
	Order  float64
}

func ensureLists(sq *sql.DB) error {
	var name string
	err := sq.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'ignored'`).Scan(&name)
	missing := err == sql.ErrNoRows
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	_, err = sq.Exec(`
CREATE TABLE IF NOT EXISTS ignored (
  user_id TEXT PRIMARY KEY
);
CREATE TABLE IF NOT EXISTS room_tags (
  room_id TEXT NOT NULL,
  tag TEXT NOT NULL,
  sort_order REAL NOT NULL DEFAULT 0,
  PRIMARY KEY (room_id, tag)
);`)
	if err != nil {
		return err
	}
	if missing {
		if _, err := sq.Exec(`UPDATE session SET sync_token = ''`); err != nil {
			return err
		}
	}
	return nil
}

// SetIgnored replaces the ignored user list.
func (db *DB) SetIgnored(ids []string) error {
	tx, err := db.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM ignored`); err != nil {
		return err
	}
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO ignored (user_id) VALUES (?)`, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListIgnored returns the ignored user ids.
func (db *DB) ListIgnored() ([]string, error) {
	rows, err := db.sql.Query(`SELECT user_id FROM ignored ORDER BY user_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// IsIgnored reports whether timeline events from this user are hidden.
func (db *DB) IsIgnored(userID string) bool {
	var n int
	err := db.sql.QueryRow(`SELECT COUNT(*) FROM ignored WHERE user_id = ?`, userID).Scan(&n)
	return err == nil && n > 0
}

// ReplaceRoomTags replaces every tag stored for one room.
func (db *DB) ReplaceRoomTags(roomID string, tags []RoomTag) error {
	tx, err := db.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM room_tags WHERE room_id = ?`, roomID); err != nil {
		return err
	}
	for _, tag := range tags {
		if tag.Tag == "" {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO room_tags (room_id, tag, sort_order) VALUES (?, ?, ?)`, roomID, tag.Tag, tag.Order); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListRoomTags returns every stored room tag.
func (db *DB) ListRoomTags() ([]RoomTag, error) {
	rows, err := db.sql.Query(`SELECT room_id, tag, sort_order FROM room_tags`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RoomTag
	for rows.Next() {
		var tag RoomTag
		if err := rows.Scan(&tag.RoomID, &tag.Tag, &tag.Order); err != nil {
			return nil, err
		}
		out = append(out, tag)
	}
	return out, rows.Err()
}
