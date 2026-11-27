// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package storage

import "database/sql"

// SetURLGrab stores an explicit on or off choice for one room.
func (db *DB) SetURLGrab(roomID string, enabled bool) error {
	if roomID == "" {
		return nil
	}
	on := 0
	if enabled {
		on = 1
	}
	_, err := db.sql.Exec(`INSERT INTO url_grab (room_id, enabled) VALUES (?, ?)
		ON CONFLICT(room_id) DO UPDATE SET enabled = excluded.enabled`, roomID, on)
	return err
}

// URLGrab returns the explicit choice. The second result is false when the room has none.
func (db *DB) URLGrab(roomID string) (bool, bool, error) {
	var on int
	err := db.sql.QueryRow(`SELECT enabled FROM url_grab WHERE room_id = ?`, roomID).Scan(&on)
	if err == sql.ErrNoRows {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	return on != 0, true, nil
}

// SetURLFile records the file stem owned by a room.
func (db *DB) SetURLFile(roomID, name string) error {
	if roomID == "" || name == "" {
		return nil
	}
	_, err := db.sql.Exec(`INSERT INTO url_file (room_id, name) VALUES (?, ?)
		ON CONFLICT(room_id) DO UPDATE SET name = excluded.name`, roomID, name)
	return err
}

// URLFile returns the stem this room already uses.
func (db *DB) URLFile(roomID string) (string, bool, error) {
	var name string
	err := db.sql.QueryRow(`SELECT name FROM url_file WHERE room_id = ?`, roomID).Scan(&name)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return name, true, nil
}

// URLFileOwners maps a file stem to the room that owns it.
func (db *DB) URLFileOwners() (map[string]string, error) {
	rows, err := db.sql.Query(`SELECT room_id, name FROM url_file`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var roomID, name string
		if err := rows.Scan(&roomID, &name); err != nil {
			return nil, err
		}
		out[name] = roomID
	}
	return out, rows.Err()
}
