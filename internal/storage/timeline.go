// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package storage

import "database/sql"

// HasMessage reports whether this event is already stored.
func (db *DB) HasMessage(roomID, eventID string) bool {
	var one int
	err := db.sql.QueryRow(`SELECT 1 FROM messages WHERE room_id = ? AND event_id = ?`, roomID, eventID).Scan(&one)
	return err == nil
}

// SaveEdit records the latest replacement for a target event and applies it when the target exists.
func (db *DB) SaveEdit(e Edit) error {
	if e.RoomID == "" || e.TargetID == "" {
		return nil
	}
	tx, err := db.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO edits (room_id, target_id, body, formatted, timestamp) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(room_id, target_id) DO UPDATE SET
		  body = excluded.body,
		  formatted = excluded.formatted,
		  timestamp = excluded.timestamp
		WHERE excluded.timestamp >= edits.timestamp`,
		e.RoomID, e.TargetID, e.Body, e.Formatted, e.Timestamp); err != nil {
		return err
	}
	var body, formatted string
	if err := tx.QueryRow(`SELECT body, formatted FROM edits WHERE room_id = ? AND target_id = ?`, e.RoomID, e.TargetID).Scan(&body, &formatted); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE messages SET body = ?, formatted = ? WHERE room_id = ? AND event_id = ?`,
		body, formatted, e.RoomID, e.TargetID); err != nil {
		return err
	}
	return tx.Commit()
}

// AddReaction stores one annotation. A later event for the same user and key replaces it.
func (db *DB) AddReaction(r Reaction) error {
	if r.RoomID == "" || r.EventID == "" || r.TargetID == "" || r.Key == "" {
		return nil
	}
	tx, err := db.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM reactions WHERE room_id = ? AND target_id = ? AND sender = ? AND key = ?`,
		r.RoomID, r.TargetID, r.Sender, r.Key); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO reactions (room_id, event_id, target_id, sender, key) VALUES (?, ?, ?, ?, ?)`,
		r.RoomID, r.EventID, r.TargetID, r.Sender, r.Key); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteReaction removes one annotation event.
func (db *DB) DeleteReaction(roomID, eventID string) error {
	_, err := db.sql.Exec(`DELETE FROM reactions WHERE room_id = ? AND event_id = ?`, roomID, eventID)
	return err
}

// ClearReactions removes every annotation on a target.
func (db *DB) ClearReactions(roomID, targetID string) error {
	_, err := db.sql.Exec(`DELETE FROM reactions WHERE room_id = ? AND target_id = ?`, roomID, targetID)
	return err
}

// Reactions returns annotations in a room.
func (db *DB) Reactions(roomID string) ([]Reaction, error) {
	rows, err := db.sql.Query(`SELECT room_id, event_id, target_id, sender, key FROM reactions WHERE room_id = ? ORDER BY key, sender`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Reaction
	for rows.Next() {
		var r Reaction
		if err := rows.Scan(&r.RoomID, &r.EventID, &r.TargetID, &r.Sender, &r.Key); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// OwnReaction returns the event id of this user's annotation, if they have one.
func (db *DB) OwnReaction(roomID, targetID, sender, key string) (string, error) {
	var eventID string
	err := db.sql.QueryRow(`SELECT event_id FROM reactions WHERE room_id = ? AND target_id = ? AND sender = ? AND key = ?`,
		roomID, targetID, sender, key).Scan(&eventID)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return eventID, err
}

// AddUnread bumps the badge for a room.
func (db *DB) AddUnread(roomID string, highlight bool) error {
	if roomID == "" {
		return nil
	}
	flag := 0
	if highlight {
		flag = 1
	}
	_, err := db.sql.Exec(`INSERT INTO unread (room_id, count, highlight) VALUES (?, 1, ?)
		ON CONFLICT(room_id) DO UPDATE SET count = unread.count + 1, highlight = MAX(unread.highlight, excluded.highlight)`,
		roomID, flag)
	return err
}

// ClearUnread drops the badge for a room.
func (db *DB) ClearUnread(roomID string) error {
	_, err := db.sql.Exec(`DELETE FROM unread WHERE room_id = ?`, roomID)
	return err
}

// ListUnread returns badges keyed by room id.
func (db *DB) ListUnread() (map[string]Unread, error) {
	rows, err := db.sql.Query(`SELECT room_id, count, highlight FROM unread WHERE count > 0`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Unread{}
	for rows.Next() {
		var room string
		var u Unread
		var highlight int
		if err := rows.Scan(&room, &u.Count, &highlight); err != nil {
			return nil, err
		}
		u.Highlight = highlight != 0
		out[room] = u
	}
	return out, rows.Err()
}

// SetLocalPath records where a downloaded file was written.
func (db *DB) SetLocalPath(roomID, eventID, path string) error {
	_, err := db.sql.Exec(`UPDATE messages SET local_path = ? WHERE room_id = ? AND event_id = ?`, path, roomID, eventID)
	return err
}
