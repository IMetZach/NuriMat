// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package storage

// PackImage is one shortcode from an image pack.
// An empty RoomID is the account's personal pack.
type PackImage struct {
	RoomID    string
	StateKey  string
	Shortcode string
	Body      string
}

// EmoteRoom is one pack a user has enabled from m.image_pack.rooms.
type EmoteRoom struct {
	RoomID   string
	StateKey string
}

// ReplacePack replaces every shortcode stored for one pack.
func (db *DB) ReplacePack(roomID, stateKey string, images []PackImage) error {
	tx, err := db.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM image_packs WHERE room_id = ? AND state_key = ?`, roomID, stateKey); err != nil {
		return err
	}
	for _, image := range images {
		if image.Shortcode == "" {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO image_packs (room_id, state_key, shortcode, body) VALUES (?, ?, ?, ?)`,
			roomID, stateKey, image.Shortcode, image.Body); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListPackImages returns every stored pack image.
func (db *DB) ListPackImages() ([]PackImage, error) {
	rows, err := db.sql.Query(`SELECT room_id, state_key, shortcode, body FROM image_packs ORDER BY room_id, state_key, shortcode`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PackImage
	for rows.Next() {
		var image PackImage
		if err := rows.Scan(&image.RoomID, &image.StateKey, &image.Shortcode, &image.Body); err != nil {
			return nil, err
		}
		out = append(out, image)
	}
	return out, rows.Err()
}

// ReplaceEmoteRooms replaces the account's enabled image-pack rooms.
func (db *DB) ReplaceEmoteRooms(rooms []EmoteRoom) error {
	tx, err := db.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM emote_rooms`); err != nil {
		return err
	}
	for _, room := range rooms {
		if room.RoomID == "" {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO emote_rooms (room_id, state_key) VALUES (?, ?)`, room.RoomID, room.StateKey); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListEmoteRooms returns the enabled image-pack rooms.
func (db *DB) ListEmoteRooms() ([]EmoteRoom, error) {
	rows, err := db.sql.Query(`SELECT room_id, state_key FROM emote_rooms ORDER BY room_id, state_key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EmoteRoom
	for rows.Next() {
		var room EmoteRoom
		if err := rows.Scan(&room.RoomID, &room.StateKey); err != nil {
			return nil, err
		}
		out = append(out, room)
	}
	return out, rows.Err()
}
