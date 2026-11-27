// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package storage

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
)

// SetEncrypted records that the room has m.room.encryption.
func (db *DB) SetEncrypted(roomID string, on bool) error {
	if err := db.EnsureRoom(roomID); err != nil {
		return err
	}
	value := 0
	if on {
		value = 1
	}
	_, err := db.sql.Exec(`UPDATE rooms SET encrypted = ? WHERE id = ?`, value, roomID)
	return err
}

// PickleKey returns the local Olm pickle key, creating it on first use.
// It lives in the state database, never in config.toml.
func (db *DB) PickleKey() ([]byte, error) {
	raw, err := db.LoadAccountData("nurimat.pickle")
	if err != nil {
		return nil, err
	}
	if len(raw) > 0 {
		return hex.DecodeString(string(raw))
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	if err := db.SaveAccountData("nurimat.pickle", []byte(hex.EncodeToString(buf))); err != nil {
		return nil, err
	}
	return buf, nil
}

// CryptoPath is the Megolm store beside the state database.
func (db *DB) CryptoPath() string {
	return filepath.Join(filepath.Dir(db.path), "crypto.db")
}

// SetHistoryVisibility stores m.room.history_visibility.
func (db *DB) SetHistoryVisibility(roomID, visibility string) error {
	if visibility == "" {
		return nil
	}
	if err := db.EnsureRoom(roomID); err != nil {
		return err
	}
	_, err := db.sql.Exec(`UPDATE rooms SET history_visibility = ? WHERE id = ?`, visibility, roomID)
	return err
}

// SetSuccessor records the room that replaced this one.
func (db *DB) SetSuccessor(roomID, successor string) error {
	if err := db.EnsureRoom(roomID); err != nil {
		return err
	}
	_, err := db.sql.Exec(`UPDATE rooms SET successor = ? WHERE id = ?`, successor, roomID)
	return err
}

// SetPrevBatchIfEmpty keeps the first backwards pagination token.
func (db *DB) SetPrevBatchIfEmpty(roomID, token string) error {
	if token == "" {
		return nil
	}
	_, err := db.sql.Exec(`UPDATE rooms SET prev_batch = ? WHERE id = ? AND prev_batch = ''`, token, roomID)
	return err
}

// SetPrevBatch replaces the backwards pagination token.
func (db *DB) SetPrevBatch(roomID, token string) error {
	_, err := db.sql.Exec(`UPDATE rooms SET prev_batch = ? WHERE id = ?`, token, roomID)
	return err
}

// SetJoinedTS records when this user joined. Later join events replace it.
func (db *DB) SetJoinedTS(roomID, userID string, ts int64) error {
	if ts <= 0 {
		return nil
	}
	_, err := db.sql.Exec(`UPDATE members SET joined_ts = ? WHERE room_id = ? AND user_id = ? AND (joined_ts = 0 OR joined_ts < ?)`, ts, roomID, userID, ts)
	return err
}

// SetPresence stores a user's latest presence.
func (db *DB) SetPresence(userID, presence string) error {
	if userID == "" {
		return nil
	}
	_, err := db.sql.Exec(`INSERT INTO presence (user_id, presence) VALUES (?, ?)
		ON CONFLICT(user_id) DO UPDATE SET presence = excluded.presence`, userID, presence)
	return err
}

// SetReceipt stores the latest read receipt for one user in a room.
func (db *DB) SetReceipt(roomID, userID, eventID string) error {
	if roomID == "" || userID == "" || eventID == "" {
		return nil
	}
	_, err := db.sql.Exec(`INSERT INTO receipts (room_id, user_id, event_id) VALUES (?, ?, ?)
		ON CONFLICT(room_id, user_id) DO UPDATE SET event_id = excluded.event_id`, roomID, userID, eventID)
	return err
}

// Receipts returns read markers for a room.
func (db *DB) Receipts(roomID string) ([]Receipt, error) {
	rows, err := db.sql.Query(`SELECT room_id, user_id, event_id FROM receipts WHERE room_id = ?`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Receipt
	for rows.Next() {
		var r Receipt
		if err := rows.Scan(&r.RoomID, &r.UserID, &r.EventID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SavePower writes the power levels used by the palette.
func (db *DB) SavePower(p Power) error {
	if p.RoomID == "" {
		return nil
	}
	if p.Users == nil {
		p.Users = map[string]int{}
	}
	raw, err := json.Marshal(p.Users)
	if err != nil {
		return err
	}
	_, err = db.sql.Exec(`INSERT INTO power (room_id, users_default, events_default, invite, kick, ban, redact, users_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(room_id) DO UPDATE SET
		  users_default = excluded.users_default,
		  events_default = excluded.events_default,
		  invite = excluded.invite,
		  kick = excluded.kick,
		  ban = excluded.ban,
		  redact = excluded.redact,
		  users_json = excluded.users_json`,
		p.RoomID, p.UsersDefault, p.EventsDefault, p.Invite, p.Kick, p.Ban, p.Redact, string(raw))
	return err
}

// Power returns stored power levels, or the spec defaults when the room has none yet.
func (db *DB) Power(roomID string) (Power, error) {
	p := defaultPower(roomID)
	var raw string
	err := db.sql.QueryRow(`SELECT users_default, events_default, invite, kick, ban, redact, users_json FROM power WHERE room_id = ?`, roomID).
		Scan(&p.UsersDefault, &p.EventsDefault, &p.Invite, &p.Kick, &p.Ban, &p.Redact, &raw)
	if err == sql.ErrNoRows {
		return p, nil
	}
	if err != nil {
		return Power{}, err
	}
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &p.Users); err != nil {
			return Power{}, err
		}
	}
	return p, nil
}

func defaultPower(roomID string) Power {
	return Power{
		RoomID:        roomID,
		UsersDefault:  0,
		EventsDefault: 0,
		Invite:        0,
		Kick:          50,
		Ban:           50,
		Redact:        50,
		Users:         map[string]int{},
	}
}

// SaveAccountData stores one account-data blob.
func (db *DB) SaveAccountData(typ string, raw []byte) error {
	_, err := db.sql.Exec(`INSERT INTO account_data (type, json) VALUES (?, ?)
		ON CONFLICT(type) DO UPDATE SET json = excluded.json`, typ, string(raw))
	return err
}

// LoadAccountData returns one account-data blob.
func (db *DB) LoadAccountData(typ string) ([]byte, error) {
	var raw string
	err := db.sql.QueryRow(`SELECT json FROM account_data WHERE type = ?`, typ).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return []byte(raw), nil
}

// RedactMessage replaces a stored event body.
func (db *DB) RedactMessage(roomID, eventID string) error {
	_, err := db.sql.Exec(`UPDATE messages SET body = '[redacted]' WHERE room_id = ? AND event_id = ?`, roomID, eventID)
	return err
}
