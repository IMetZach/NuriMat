// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"

	"gitlab.com/nurinet/nurimat/internal/storage"
)

func TestSyncStoresRoomsMessagesAndDirect(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "nurimat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	client := New(db, nil, "nurimat")
	client.userID = "@me:example.org"

	ada := "@ada:example.org"
	resp := &mautrix.RespSync{
		AccountData: mautrix.SyncEventsList{Events: []*event.Event{
			testEvent(t, event.AccountDataDirectChats, "", "", 0, nil, map[string][]string{
				"@ada:example.org": {"!dm:example.org"},
			}),
		}},
		Rooms: mautrix.RespSyncRooms{
			Join: map[id.RoomID]*mautrix.SyncJoinedRoom{
				"!dm:example.org": {
					State: mautrix.SyncEventsList{Events: []*event.Event{
						testEvent(t, event.StateRoomName, "$name", "@me:example.org", 1, strPtr(""), map[string]string{"name": "Ada"}),
						testEvent(t, event.StateMember, "$join", "@me:example.org", 1, &ada, map[string]string{"membership": "join", "displayname": "Ada Lovelace"}),
					}},
					Timeline: mautrix.SyncTimeline{SyncEventsList: mautrix.SyncEventsList{Events: []*event.Event{
						testEvent(t, event.EventMessage, "$text", ada, 10, nil, map[string]string{"msgtype": "m.text", "body": "hello"}),
						testEvent(t, event.EventMessage, "$emote", ada, 11, nil, map[string]string{"msgtype": "m.emote", "body": "waves"}),
						testEvent(t, event.EventMessage, "$notice", ada, 12, nil, map[string]string{"msgtype": "m.notice", "body": "bots"}),
						testEvent(t, event.EventMessage, "$image", ada, 13, nil, map[string]string{"msgtype": "m.image", "body": "cat.png"}),
						testEvent(t, event.EventEncrypted, "$enc", ada, 14, nil, map[string]string{}),
					}}},
				},
				"!group:example.org": {
					State: mautrix.SyncEventsList{Events: []*event.Event{
						testEvent(t, event.StateCanonicalAlias, "$alias", "@me:example.org", 2, strPtr(""), map[string]string{"alias": "#general:example.org"}),
					}},
					Timeline: mautrix.SyncTimeline{SyncEventsList: mautrix.SyncEventsList{Events: []*event.Event{
						testEvent(t, event.EventMessage, "$g", "@me:example.org", 30, nil, map[string]string{"msgtype": "m.text", "body": "hi"}),
					}}},
				},
			},
		},
	}
	if !client.onSync(context.Background(), resp, "") {
		t.Fatal("onSync stopped processing")
	}
	rooms, err := db.ListRooms()
	if err != nil {
		t.Fatal(err)
	}
	dms, groups := SplitBands(rooms)
	if len(dms) != 1 || dms[0].ID != "!dm:example.org" || dms[0].Name != "Ada" {
		t.Fatalf("dms: %+v", dms)
	}
	if len(groups) != 1 || groups[0].ID != "!group:example.org" || groups[0].Name != "#general:example.org" {
		t.Fatalf("groups: %+v", groups)
	}
	if dms[0].LastActivity != 14 || groups[0].LastActivity != 30 {
		t.Fatalf("recency dm=%d group=%d", dms[0].LastActivity, groups[0].LastActivity)
	}
	msgs, err := db.ListMessages("!dm:example.org")
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 5 {
		t.Fatalf("messages: %+v", msgs)
	}
	label := SenderLabel("Ada Lovelace", ada)
	if got := RenderLine(label, msgs[0].Body, msgs[0].MsgType); got != "Ada Lovelace: hello" {
		t.Fatal(got)
	}
	if got := RenderLine(label, msgs[1].Body, msgs[1].MsgType); got != "* Ada Lovelace waves" {
		t.Fatal(got)
	}
	if got := RenderLine(label, msgs[2].Body, msgs[2].MsgType); got != "[notice] Ada Lovelace: bots" {
		t.Fatal(got)
	}
	if msgs[3].MsgType != "m.image" || msgs[3].Body != "cat.png" {
		t.Fatalf("image: %+v", msgs[3])
	}
	if got := RenderLine(label, msgs[3].Body, msgs[3].MsgType); got != "Ada Lovelace: cat.png" {
		t.Fatal(got)
	}
	if msgs[4].Body != "[encrypted]" {
		t.Fatalf("encrypted: %+v", msgs[4])
	}
	members, err := db.ListJoined("!dm:example.org")
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 1 || members[0].DisplayName != "Ada Lovelace" {
		t.Fatalf("members: %+v", members)
	}

	if !client.onSync(context.Background(), resp, "") {
		t.Fatal("second sync")
	}
	again, err := db.ListMessages("!dm:example.org")
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != len(msgs) {
		t.Fatalf("sync was not idempotent: %d", len(again))
	}
}

func TestLeftDirectRoomIsNotRecreated(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "nurimat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.EnsureRoom("!gone:radnimax.org"); err != nil {
		t.Fatal(err)
	}
	if err := db.SetDirectRooms([]string{"!gone:radnimax.org", "!missing:radnimax.org"}); err != nil {
		t.Fatal(err)
	}
	rooms, err := db.ListRooms()
	if err != nil {
		t.Fatal(err)
	}
	if len(rooms) != 1 || rooms[0].ID != "!gone:radnimax.org" || !rooms[0].Direct {
		t.Fatalf("direct list must not create rooms: %+v", rooms)
	}
	client := New(db, nil, "nurimat")
	client.userID = "@me:example.org"
	resp := &mautrix.RespSync{
		AccountData: mautrix.SyncEventsList{Events: []*event.Event{
			testEvent(t, event.AccountDataDirectChats, "", "", 0, nil, map[string][]string{
				"@ada:radnimax.org": {"!gone:radnimax.org"},
			}),
		}},
	}
	if !client.onSync(context.Background(), resp, "since") {
		t.Fatal("sync stopped")
	}
	rooms, err = db.ListRooms()
	if err != nil {
		t.Fatal(err)
	}
	if len(rooms) != 0 {
		t.Fatalf("left direct room came back: %+v", rooms)
	}
}

func TestSyncSpaceTree(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "nurimat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	client := New(db, nil, "nurimat")
	empty := ""
	channel := "!chan:example.org"
	resp := &mautrix.RespSync{
		Rooms: mautrix.RespSyncRooms{
			Join: map[id.RoomID]*mautrix.SyncJoinedRoom{
				"!space:example.org": {
					State: mautrix.SyncEventsList{Events: []*event.Event{
						testEvent(t, event.StateCreate, "$create", "@me:example.org", 1, &empty, map[string]string{"type": "m.space"}),
						testEvent(t, event.StateRoomName, "$name", "@me:example.org", 1, &empty, map[string]string{"name": "Engineering"}),
						testEvent(t, event.StateSpaceChild, "$child", "@me:example.org", 2, &channel, map[string]any{"via": []string{"example.org"}, "order": "1"}),
					}},
				},
				"!chan:example.org": {
					State: mautrix.SyncEventsList{Events: []*event.Event{
						testEvent(t, event.StateRoomName, "$cname", "@me:example.org", 1, &empty, map[string]string{"name": "general"}),
					}},
				},
				"!friends:example.org": {
					State: mautrix.SyncEventsList{Events: []*event.Event{
						testEvent(t, event.StateRoomName, "$fname", "@me:example.org", 1, &empty, map[string]string{"name": "Friends"}),
					}},
				},
			},
		},
	}
	if !client.onSync(context.Background(), resp, "") {
		t.Fatal("onSync")
	}
	rooms, err := db.ListRooms()
	if err != nil {
		t.Fatal(err)
	}
	edges, err := db.ListSpaceChildren()
	if err != nil {
		t.Fatal(err)
	}
	sidebar := BuildSidebar(rooms, edges)
	if len(sidebar.Groups) != 1 || sidebar.Groups[0].Name != "Friends" {
		t.Fatalf("groups: %+v", sidebar.Groups)
	}
	if len(sidebar.Spaces) != 1 || sidebar.Spaces[0].Room.Name != "Engineering" {
		t.Fatalf("spaces: %+v", sidebar.Spaces)
	}
	if len(sidebar.Spaces[0].Children) != 1 || sidebar.Spaces[0].Children[0].Room.Name != "general" {
		t.Fatalf("channels: %+v", sidebar.Spaces[0].Children)
	}
}

func testEvent(t *testing.T, typ event.Type, eventID, sender string, ts int64, stateKey *string, content any) *event.Event {
	t.Helper()
	raw, err := json.Marshal(content)
	if err != nil {
		t.Fatal(err)
	}
	return &event.Event{
		Type:      typ,
		ID:        id.EventID(eventID),
		Sender:    id.UserID(sender),
		Timestamp: ts,
		StateKey:  stateKey,
		Content:   event.Content{VeryRaw: raw},
	}
}

func strPtr(s string) *string { return &s }
