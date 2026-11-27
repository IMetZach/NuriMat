// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package storage

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Session is the single logged-in Matrix account stored on disk.
type Session struct {
	Homeserver  string
	UserID      string
	DeviceID    string
	AccessToken string
	SyncToken   string
	FilterID    string
}

// Room is one joined room in the sidebar.
type Room struct {
	ID                string
	Name              string
	LastActivity      int64
	Direct            bool
	Space             bool
	HistoryVisibility string
	Successor         string
	PrevBatch         string
	Encrypted         bool
	Tag               string
	Notice            bool
}

// SpaceChild is one m.space.child link. Order is the sibling sort key.
type SpaceChild struct {
	SpaceID  string
	ChildID  string
	Order    string
	OriginTS int64
}

// Member is one user in a room.
type Member struct {
	RoomID      string
	UserID      string
	DisplayName string
	Membership  string
	JoinedTS    int64
	Presence    string
}

// Power is the slice of m.room.power_levels the palette needs.
type Power struct {
	RoomID        string
	UsersDefault  int
	EventsDefault int
	Invite        int
	Kick          int
	Ban           int
	Redact        int
	Users         map[string]int
}

// Receipt is one user's read marker in a room.
type Receipt struct {
	RoomID  string
	UserID  string
	EventID string
}

// Message is one stored timeline event.
type Message struct {
	RoomID     string
	EventID    string
	Sender     string
	Body       string
	MsgType    string
	Timestamp  int64
	ReplyTo    string
	ThreadRoot string
	Formatted  string
	URL        string
	LocalPath  string
	Mention    bool
	Edited     bool
}

// Edit is the latest m.replace for one target event.
type Edit struct {
	RoomID    string
	TargetID  string
	Body      string
	Formatted string
	Timestamp int64
}

// Reaction is one m.annotation.
type Reaction struct {
	RoomID   string
	EventID  string
	TargetID string
	Sender   string
	Key      string
}

// Unread is the badge for one room.
type Unread struct {
	Count     int
	Highlight bool
}

// DB is the nurimat state file. The file mode is 0600.
type DB struct {
	sql  *sql.DB
	path string
}

// Open creates or opens the SQLite database at path.
func Open(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return nil, err
	}
	sq, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(DELETE)")
	if err != nil {
		return nil, err
	}
	sq.SetMaxOpenConns(1)
	if err := migrate(sq); err != nil {
		sq.Close()
		return nil, err
	}
	return &DB{sql: sq, path: path}, nil
}

// Close releases the database.
func (db *DB) Close() error {
	if db == nil || db.sql == nil {
		return nil
	}
	return db.sql.Close()
}

// Path returns the database file path.
func (db *DB) Path() string { return db.path }

func migrate(sq *sql.DB) error {
	_, err := sq.Exec(`
CREATE TABLE IF NOT EXISTS session (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  homeserver TEXT NOT NULL DEFAULT '',
  user_id TEXT NOT NULL DEFAULT '',
  device_id TEXT NOT NULL DEFAULT '',
  access_token TEXT NOT NULL DEFAULT '',
  sync_token TEXT NOT NULL DEFAULT '',
  filter_id TEXT NOT NULL DEFAULT ''
);
INSERT OR IGNORE INTO session (id) VALUES (1);

CREATE TABLE IF NOT EXISTS rooms (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  last_activity INTEGER NOT NULL DEFAULT 0,
  direct INTEGER NOT NULL DEFAULT 0,
  space INTEGER NOT NULL DEFAULT 0,
  history_visibility TEXT NOT NULL DEFAULT 'shared',
  successor TEXT NOT NULL DEFAULT '',
  prev_batch TEXT NOT NULL DEFAULT '',
  encrypted INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS members (
  room_id TEXT NOT NULL,
  user_id TEXT NOT NULL,
  display_name TEXT NOT NULL DEFAULT '',
  membership TEXT NOT NULL DEFAULT '',
  joined_ts INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (room_id, user_id)
);

CREATE TABLE IF NOT EXISTS messages (
  room_id TEXT NOT NULL,
  event_id TEXT NOT NULL,
  sender TEXT NOT NULL,
  body TEXT NOT NULL,
  msgtype TEXT NOT NULL,
  timestamp INTEGER NOT NULL,
  reply_to TEXT NOT NULL DEFAULT '',
  thread_root TEXT NOT NULL DEFAULT '',
  formatted TEXT NOT NULL DEFAULT '',
  url TEXT NOT NULL DEFAULT '',
  local_path TEXT NOT NULL DEFAULT '',
  mention INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (room_id, event_id)
);

CREATE TABLE IF NOT EXISTS space_children (
  space_id TEXT NOT NULL,
  child_id TEXT NOT NULL,
  sort_order TEXT NOT NULL DEFAULT '',
  origin_ts INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (space_id, child_id)
);
`)
	if err != nil {
		return err
	}
	hasSpace, err := columnExists(sq, "rooms", "space")
	if err != nil {
		return err
	}
	if !hasSpace {
		if _, err := sq.Exec(`ALTER TABLE rooms ADD COLUMN space INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
		// The previous sync token skipped room state. Drop it once so the next
		// sync is initial and includes m.room.create and m.space.child.
		if _, err := sq.Exec(`UPDATE session SET sync_token = ''`); err != nil {
			return err
		}
	}
	if err := ensureRoomState(sq); err != nil {
		return err
	}
	if err := ensureMessageState(sq); err != nil {
		return err
	}
	if err := ensureLists(sq); err != nil {
		return err
	}
	_, err = sq.Exec(`
CREATE TABLE IF NOT EXISTS presence (
  user_id TEXT PRIMARY KEY,
  presence TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS receipts (
  room_id TEXT NOT NULL,
  user_id TEXT NOT NULL,
  event_id TEXT NOT NULL,
  PRIMARY KEY (room_id, user_id)
);
CREATE TABLE IF NOT EXISTS power (
  room_id TEXT PRIMARY KEY,
  users_default INTEGER NOT NULL DEFAULT 0,
  events_default INTEGER NOT NULL DEFAULT 0,
  invite INTEGER NOT NULL DEFAULT 0,
  kick INTEGER NOT NULL DEFAULT 50,
  ban INTEGER NOT NULL DEFAULT 50,
  redact INTEGER NOT NULL DEFAULT 50,
  users_json TEXT NOT NULL DEFAULT '{}'
);
CREATE TABLE IF NOT EXISTS account_data (
  type TEXT PRIMARY KEY,
  json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS edits (
  room_id TEXT NOT NULL,
  target_id TEXT NOT NULL,
  body TEXT NOT NULL,
  formatted TEXT NOT NULL DEFAULT '',
  timestamp INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (room_id, target_id)
);
CREATE TABLE IF NOT EXISTS reactions (
  room_id TEXT NOT NULL,
  event_id TEXT NOT NULL,
  target_id TEXT NOT NULL,
  sender TEXT NOT NULL,
  key TEXT NOT NULL,
  PRIMARY KEY (room_id, event_id)
);
CREATE TABLE IF NOT EXISTS unread (
  room_id TEXT PRIMARY KEY,
  count INTEGER NOT NULL DEFAULT 0,
  highlight INTEGER NOT NULL DEFAULT 0
);`)
	return err
}

func ensureRoomState(sq *sql.DB) error {
	cols := []struct{ table, name, ddl string }{
		{"rooms", "history_visibility", `ALTER TABLE rooms ADD COLUMN history_visibility TEXT NOT NULL DEFAULT 'shared'`},
		{"rooms", "successor", `ALTER TABLE rooms ADD COLUMN successor TEXT NOT NULL DEFAULT ''`},
		{"rooms", "prev_batch", `ALTER TABLE rooms ADD COLUMN prev_batch TEXT NOT NULL DEFAULT ''`},
		{"rooms", "encrypted", `ALTER TABLE rooms ADD COLUMN encrypted INTEGER NOT NULL DEFAULT 0`},
		{"members", "joined_ts", `ALTER TABLE members ADD COLUMN joined_ts INTEGER NOT NULL DEFAULT 0`},
	}
	reset := false
	for _, col := range cols {
		ok, err := columnExists(sq, col.table, col.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := sq.Exec(col.ddl); err != nil {
			return err
		}
		reset = true
	}
	if reset {
		if _, err := sq.Exec(`UPDATE session SET sync_token = ''`); err != nil {
			return err
		}
	}
	return nil
}

func ensureMessageState(sq *sql.DB) error {
	cols := []struct{ name, ddl string }{
		{"reply_to", `ALTER TABLE messages ADD COLUMN reply_to TEXT NOT NULL DEFAULT ''`},
		{"thread_root", `ALTER TABLE messages ADD COLUMN thread_root TEXT NOT NULL DEFAULT ''`},
		{"formatted", `ALTER TABLE messages ADD COLUMN formatted TEXT NOT NULL DEFAULT ''`},
		{"url", `ALTER TABLE messages ADD COLUMN url TEXT NOT NULL DEFAULT ''`},
		{"local_path", `ALTER TABLE messages ADD COLUMN local_path TEXT NOT NULL DEFAULT ''`},
		{"mention", `ALTER TABLE messages ADD COLUMN mention INTEGER NOT NULL DEFAULT 0`},
	}
	reset := false
	for _, col := range cols {
		ok, err := columnExists(sq, "messages", col.name)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		if _, err := sq.Exec(col.ddl); err != nil {
			return err
		}
		reset = true
	}
	if reset {
		if _, err := sq.Exec(`UPDATE session SET sync_token = ''`); err != nil {
			return err
		}
	}
	return nil
}

func columnExists(sq *sql.DB, table, column string) (bool, error) {
	rows, err := sq.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}

// Session reads the stored account.
func (db *DB) Session() (Session, error) {
	var s Session
	err := db.sql.QueryRow(`SELECT homeserver, user_id, device_id, access_token, sync_token, filter_id FROM session WHERE id = 1`).
		Scan(&s.Homeserver, &s.UserID, &s.DeviceID, &s.AccessToken, &s.SyncToken, &s.FilterID)
	return s, err
}

// SaveLogin writes the account. A different user id clears rooms and the sync token.
func (db *DB) SaveLogin(s Session) error {
	old, err := db.Session()
	if err != nil {
		return err
	}
	if s.Homeserver == "" {
		s.Homeserver = old.Homeserver
	}
	if s.UserID == "" {
		s.UserID = old.UserID
	}
	if s.DeviceID == "" {
		s.DeviceID = old.DeviceID
	}
	if s.AccessToken == "" {
		s.AccessToken = old.AccessToken
	}
	syncToken, filterID := old.SyncToken, old.FilterID
	tx, err := db.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if old.UserID != "" && s.UserID != "" && old.UserID != s.UserID {
		if _, err := tx.Exec(`DELETE FROM messages`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM members`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM rooms`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM space_children`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM receipts`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM power`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM edits`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM reactions`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM unread`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM ignored`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM room_tags`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM image_packs`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM emote_rooms`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM url_grab`); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM account_data WHERE type = 'nurimat.pickle'`); err != nil {
			return err
		}
		syncToken, filterID = "", ""
	}
	_, err = tx.Exec(`UPDATE session SET homeserver = ?, user_id = ?, device_id = ?, access_token = ?, sync_token = ?, filter_id = ? WHERE id = 1`,
		s.Homeserver, s.UserID, s.DeviceID, s.AccessToken, syncToken, filterID)
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if old.UserID != "" && s.UserID != "" && old.UserID != s.UserID {
		_ = os.Remove(filepath.Join(filepath.Dir(db.path), "crypto.db"))
	}
	return nil
}

// ClearToken forgets the access token and keeps the device id.
func (db *DB) ClearToken() error {
	_, err := db.sql.Exec(`UPDATE session SET access_token = '' WHERE id = 1`)
	return err
}

// SaveFilterID stores the sync filter id.
func (db *DB) SaveFilterID(filterID string) error {
	_, err := db.sql.Exec(`UPDATE session SET filter_id = ? WHERE id = 1`, filterID)
	return err
}

// LoadFilterID returns the stored sync filter id.
func (db *DB) LoadFilterID() (string, error) {
	var id string
	err := db.sql.QueryRow(`SELECT filter_id FROM session WHERE id = 1`).Scan(&id)
	return id, err
}

// SaveNextBatch stores the sync token.
func (db *DB) SaveNextBatch(token string) error {
	_, err := db.sql.Exec(`UPDATE session SET sync_token = ? WHERE id = 1`, token)
	return err
}

// LoadNextBatch returns the stored sync token.
func (db *DB) LoadNextBatch() (string, error) {
	var token string
	err := db.sql.QueryRow(`SELECT sync_token FROM session WHERE id = 1`).Scan(&token)
	return token, err
}

// EnsureRoom inserts a room if it is not already stored. The initial name is the room id.
func (db *DB) EnsureRoom(id string) error {
	if id == "" {
		return errors.New("room id required")
	}
	_, err := db.sql.Exec(`INSERT INTO rooms (id, name, last_activity, direct) VALUES (?, ?, 0, 0) ON CONFLICT(id) DO NOTHING`, id, id)
	return err
}

// SetRoomName sets the display name from m.room.name.
func (db *DB) SetRoomName(id, name string) error {
	if name == "" {
		return nil
	}
	if err := db.EnsureRoom(id); err != nil {
		return err
	}
	_, err := db.sql.Exec(`UPDATE rooms SET name = ? WHERE id = ?`, name, id)
	return err
}

// SetRoomAlias uses the canonical alias when the room has no real name yet.
func (db *DB) SetRoomAlias(id, alias string) error {
	if alias == "" {
		return nil
	}
	if err := db.EnsureRoom(id); err != nil {
		return err
	}
	_, err := db.sql.Exec(`UPDATE rooms SET name = ? WHERE id = ? AND (name = '' OR name = id OR substr(name, 1, 1) = '#')`, alias, id)
	return err
}

// SetDirectRooms marks exactly the given rooms as direct chats.
func (db *DB) SetDirectRooms(ids []string) error {
	tx, err := db.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE rooms SET direct = 0`); err != nil {
		return err
	}
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, err := tx.Exec(`UPDATE rooms SET direct = 1 WHERE id = ?`, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteRoom removes a room and its members and messages.
func (db *DB) DeleteRoom(id string) error {
	tx, err := db.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM messages WHERE room_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM members WHERE room_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM rooms WHERE id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM space_children WHERE space_id = ? OR child_id = ?`, id, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM receipts WHERE room_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM power WHERE room_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM edits WHERE room_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM reactions WHERE room_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM unread WHERE room_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM room_tags WHERE room_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM image_packs WHERE room_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM emote_rooms WHERE room_id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteOrphanRooms removes rooms that have no members and no messages.
// keep lists rooms in this sync's join section, which are still being filled in.
func (db *DB) DeleteOrphanRooms(keep map[string]bool) error {
	rooms, err := db.ListRooms()
	if err != nil {
		return err
	}
	for _, room := range rooms {
		if keep[room.ID] {
			continue
		}
		var members, messages int
		if err := db.sql.QueryRow(`SELECT COUNT(*) FROM members WHERE room_id = ?`, room.ID).Scan(&members); err != nil {
			return err
		}
		if members > 0 {
			continue
		}
		if err := db.sql.QueryRow(`SELECT COUNT(*) FROM messages WHERE room_id = ?`, room.ID).Scan(&messages); err != nil {
			return err
		}
		if messages > 0 {
			continue
		}
		if err := db.DeleteRoom(room.ID); err != nil {
			return err
		}
	}
	return nil
}

// ListRooms returns every stored room.
func (db *DB) ListRooms() ([]Room, error) {
	rows, err := db.sql.Query(`SELECT id, name, last_activity, direct, space, history_visibility, successor, prev_batch, encrypted FROM rooms`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Room
	for rows.Next() {
		room, err := scanRoom(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, room)
	}
	return out, rows.Err()
}

func scanRoom(rows interface {
	Scan(dest ...any) error
}) (Room, error) {
	var r Room
	var direct, space, encrypted int
	if err := rows.Scan(&r.ID, &r.Name, &r.LastActivity, &direct, &space, &r.HistoryVisibility, &r.Successor, &r.PrevBatch, &encrypted); err != nil {
		return Room{}, err
	}
	r.Direct = direct != 0
	r.Space = space != 0
	r.Encrypted = encrypted != 0
	return r, nil
}

// Room returns one stored room.
func (db *DB) Room(id string) (Room, error) {
	row := db.sql.QueryRow(`SELECT id, name, last_activity, direct, space, history_visibility, successor, prev_batch, encrypted FROM rooms WHERE id = ?`, id)
	return scanRoom(row)
}

// SetSpace marks a room as a Matrix space.
func (db *DB) SetSpace(id string) error {
	if err := db.EnsureRoom(id); err != nil {
		return err
	}
	_, err := db.sql.Exec(`UPDATE rooms SET space = 1 WHERE id = ?`, id)
	return err
}

// UpsertSpaceChild records a child of a space. An empty order does not erase one already stored.
func (db *DB) UpsertSpaceChild(spaceID, childID, order string, originTS int64) error {
	if spaceID == "" || childID == "" {
		return nil
	}
	_, err := db.sql.Exec(`INSERT INTO space_children (space_id, child_id, sort_order, origin_ts) VALUES (?, ?, ?, ?)
		ON CONFLICT(space_id, child_id) DO UPDATE SET
		  sort_order = CASE WHEN excluded.sort_order != '' THEN excluded.sort_order ELSE space_children.sort_order END,
		  origin_ts = CASE WHEN excluded.origin_ts != 0 THEN excluded.origin_ts ELSE space_children.origin_ts END`,
		spaceID, childID, order, originTS)
	return err
}

// DeleteSpaceChild removes one space-child link.
func (db *DB) DeleteSpaceChild(spaceID, childID string) error {
	_, err := db.sql.Exec(`DELETE FROM space_children WHERE space_id = ? AND child_id = ?`, spaceID, childID)
	return err
}

// ListSpaceChildren returns every stored space-child link.
func (db *DB) ListSpaceChildren() ([]SpaceChild, error) {
	rows, err := db.sql.Query(`SELECT space_id, child_id, sort_order, origin_ts FROM space_children`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SpaceChild
	for rows.Next() {
		var c SpaceChild
		if err := rows.Scan(&c.SpaceID, &c.ChildID, &c.Order, &c.OriginTS); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// UpsertMember writes one membership event.
func (db *DB) UpsertMember(m Member) error {
	if m.RoomID == "" || m.UserID == "" {
		return nil
	}
	if err := db.EnsureRoom(m.RoomID); err != nil {
		return err
	}
	_, err := db.sql.Exec(`INSERT INTO members (room_id, user_id, display_name, membership) VALUES (?, ?, ?, ?)
		ON CONFLICT(room_id, user_id) DO UPDATE SET display_name = excluded.display_name, membership = excluded.membership`,
		m.RoomID, m.UserID, m.DisplayName, m.Membership)
	return err
}

// ListMembers returns every stored membership, including invites and leaves.
func (db *DB) ListMembers() ([]Member, error) {
	rows, err := db.sql.Query(`SELECT room_id, user_id, display_name, membership FROM members`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Member
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.RoomID, &m.UserID, &m.DisplayName, &m.Membership); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ListJoined returns members whose membership is join.
func (db *DB) ListJoined(roomID string) ([]Member, error) {
	rows, err := db.sql.Query(`SELECT m.room_id, m.user_id, m.display_name, m.membership, m.joined_ts, IFNULL(p.presence, '')
		FROM members m LEFT JOIN presence p ON p.user_id = m.user_id
		WHERE m.room_id = ? AND m.membership = 'join'
		ORDER BY lower(CASE WHEN m.display_name = '' THEN m.user_id ELSE m.display_name END), m.user_id`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Member
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.RoomID, &m.UserID, &m.DisplayName, &m.Membership, &m.JoinedTS, &m.Presence); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// UpsertMessage inserts or replaces one timeline row and moves recency forward.
func (db *DB) UpsertMessage(m Message) error {
	if m.RoomID == "" || m.EventID == "" {
		return nil
	}
	tx, err := db.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO rooms (id, name, last_activity, direct) VALUES (?, ?, 0, 0) ON CONFLICT(id) DO NOTHING`, m.RoomID, m.RoomID); err != nil {
		return err
	}
	mention := 0
	if m.Mention {
		mention = 1
	}
	if _, err := tx.Exec(`INSERT INTO messages (room_id, event_id, sender, body, msgtype, timestamp, reply_to, thread_root, formatted, url, local_path, mention)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(room_id, event_id) DO UPDATE SET
		  sender = excluded.sender,
		  body = excluded.body,
		  msgtype = excluded.msgtype,
		  timestamp = excluded.timestamp,
		  reply_to = excluded.reply_to,
		  thread_root = excluded.thread_root,
		  formatted = excluded.formatted,
		  url = excluded.url,
		  local_path = CASE WHEN excluded.local_path != '' THEN excluded.local_path ELSE messages.local_path END,
		  mention = excluded.mention`,
		m.RoomID, m.EventID, m.Sender, m.Body, m.MsgType, m.Timestamp, m.ReplyTo, m.ThreadRoot, m.Formatted, m.URL, m.LocalPath, mention); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE messages SET body = (SELECT body FROM edits WHERE room_id = ? AND target_id = ?),
		formatted = (SELECT formatted FROM edits WHERE room_id = ? AND target_id = ?)
		WHERE room_id = ? AND event_id = ? AND EXISTS (SELECT 1 FROM edits WHERE room_id = ? AND target_id = ?)`,
		m.RoomID, m.EventID, m.RoomID, m.EventID, m.RoomID, m.EventID, m.RoomID, m.EventID); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE rooms SET last_activity = ? WHERE id = ? AND last_activity <= ?`, m.Timestamp, m.RoomID, m.Timestamp); err != nil {
		return err
	}
	return tx.Commit()
}

// ListMessages returns the stored timeline for a room, oldest first.
func (db *DB) ListMessages(roomID string) ([]Message, error) {
	rows, err := db.sql.Query(`SELECT room_id, event_id, sender, body, msgtype, timestamp, reply_to, thread_root, formatted, url, local_path, mention,
		EXISTS(SELECT 1 FROM edits WHERE edits.room_id = messages.room_id AND edits.target_id = messages.event_id)
		FROM messages WHERE room_id = ? ORDER BY timestamp ASC, event_id ASC`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		var m Message
		var mention, edited int
		if err := rows.Scan(&m.RoomID, &m.EventID, &m.Sender, &m.Body, &m.MsgType, &m.Timestamp, &m.ReplyTo, &m.ThreadRoot, &m.Formatted, &m.URL, &m.LocalPath, &mention, &edited); err != nil {
			return nil, err
		}
		m.Mention = mention != 0
		m.Edited = edited != 0
		out = append(out, m)
	}
	return out, rows.Err()
}
