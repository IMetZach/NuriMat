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

	"github.com/IMetZach/NuriMat/internal/storage"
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

func TestBackfillLeaveKeepsRoom(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "nurimat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	client := New(db, nil, "nurimat")
	client.userID = "@me:example.org"
	me := "@me:example.org"
	ev := testEvent(t, event.StateMember, "$leave", me, 5, &me, map[string]string{"membership": "leave"})
	ev.RoomID = "!room:example.org"
	if client.applyOne(ev, me, false, false) {
		t.Fatal("historical leave dropped the room")
	}
	if _, err := db.Room("!room:example.org"); err != nil {
		t.Fatal(err)
	}
	live := testEvent(t, event.StateMember, "$leave2", me, 6, &me, map[string]string{"membership": "leave"})
	live.RoomID = "!room:example.org"
	if !client.applyOne(live, me, false, true) {
		t.Fatal("live leave should drop the room")
	}
	if _, err := db.Room("!room:example.org"); err == nil {
		t.Fatal("room still stored")
	}
}

func TestSyncRoomState(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "nurimat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	client := New(db, nil, "nurimat")
	client.userID = "@me:example.org"
	me := "@me:example.org"
	ada := "@ada:example.org"
	empty := ""
	resp := &mautrix.RespSync{
		Presence: mautrix.SyncEventsList{Events: []*event.Event{
			testEvent(t, event.EphemeralEventPresence, "", ada, 1, nil, map[string]string{"presence": "online"}),
		}},
		Rooms: mautrix.RespSyncRooms{
			Join: map[id.RoomID]*mautrix.SyncJoinedRoom{
				"!room:example.org": {
					State: mautrix.SyncEventsList{Events: []*event.Event{
						testEvent(t, event.StateHistoryVisibility, "$vis", me, 1, &empty, map[string]string{"history_visibility": "joined"}),
						testEvent(t, event.StatePowerLevels, "$pl", me, 1, &empty, map[string]any{"users": map[string]int{me: 100}, "users_default": 0, "events_default": 0, "redact": 50}),
						testEvent(t, event.StateTombstone, "$tomb", me, 2, &empty, map[string]string{"body": "upgraded", "replacement_room": "!next:example.org"}),
					}},
					Timeline: mautrix.SyncTimeline{
						PrevBatch: "page-1",
						SyncEventsList: mautrix.SyncEventsList{Events: []*event.Event{
							testEvent(t, event.EventMessage, "$text", ada, 10, nil, map[string]string{"msgtype": "m.text", "body": "hello"}),
							testEvent(t, event.EventSticker, "$stick", ada, 11, nil, map[string]string{"body": "wave"}),
							testEvent(t, event.EventRedaction, "$redact", ada, 12, nil, map[string]string{"redacts": "$text"}),
						}},
					},
					Ephemeral: mautrix.SyncEventsList{Events: []*event.Event{
						testEvent(t, event.EphemeralEventTyping, "", "", 0, nil, map[string]any{"user_ids": []string{ada}}),
						testEvent(t, event.EphemeralEventReceipt, "", "", 0, nil, map[string]any{
							"$stick": map[string]any{"m.read": map[string]any{ada: map[string]any{"ts": 11}}},
						}),
					}},
				},
			},
		},
	}
	resp.Rooms.Join["!room:example.org"].Timeline.Events[2].Redacts = "$text"
	if !client.onSync(context.Background(), resp, "") {
		t.Fatal("sync stopped")
	}
	room, err := db.Room("!room:example.org")
	if err != nil {
		t.Fatal(err)
	}
	if room.HistoryVisibility != "joined" || room.Successor != "!next:example.org" || room.PrevBatch != "page-1" {
		t.Fatalf("room: %+v", room)
	}
	msgs, err := db.ListMessages("!room:example.org")
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 2 || msgs[0].Body != "[redacted]" || msgs[1].MsgType != "m.sticker" || msgs[1].Body != "wave" {
		t.Fatalf("messages: %+v", msgs)
	}
	power, err := db.Power("!room:example.org")
	if err != nil || power.Users[me] != 100 || power.Redact != 50 {
		t.Fatalf("power: %+v %v", power, err)
	}
	receipts, err := db.Receipts("!room:example.org")
	if err != nil || len(receipts) != 1 || receipts[0].EventID != "$stick" {
		t.Fatalf("receipts: %+v %v", receipts, err)
	}
	if got := client.TypingUsers("!room:example.org"); len(got) != 1 || got[0] != ada {
		t.Fatal(got)
	}
	if err := db.UpsertMember(storage.Member{RoomID: "!room:example.org", UserID: ada, Membership: "join"}); err != nil {
		t.Fatal(err)
	}
	members, err := db.ListJoined("!room:example.org")
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 1 || members[0].Presence != "online" {
		t.Fatalf("presence: %+v", members)
	}
	select {
	case ev := <-client.Events():
		if ev.Kind != EventUpgraded || ev.Text != "!next:example.org" {
			t.Fatalf("upgrade event: %+v", ev)
		}
	default:
		t.Fatal("missing upgrade event")
	}
}

func TestSyncEditsRepliesThreadsReactions(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "nurimat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	client := New(db, nil, "nurimat")
	client.userID = "@me:example.org"
	me := "@me:example.org"
	ada := "@ada:example.org"
	resp := &mautrix.RespSync{
		Rooms: mautrix.RespSyncRooms{
			Join: map[id.RoomID]*mautrix.SyncJoinedRoom{
				"!room:example.org": {
					Timeline: mautrix.SyncTimeline{SyncEventsList: mautrix.SyncEventsList{Events: []*event.Event{
						testEvent(t, event.EventMessage, "$text", ada, 10, nil, map[string]any{
							"msgtype": "m.text", "body": "hello",
							"format": "org.matrix.custom.html", "formatted_body": "<b>hello</b>",
							"m.mentions": map[string]any{"user_ids": []string{me}},
						}),
						testEvent(t, event.EventMessage, "$edit", ada, 11, nil, map[string]any{
							"msgtype": "m.text", "body": "* hello!",
							"m.new_content": map[string]any{"msgtype": "m.text", "body": "hello!"},
							"m.relates_to":  map[string]any{"rel_type": "m.replace", "event_id": "$text"},
						}),
						testEvent(t, event.EventMessage, "$reply", ada, 12, nil, map[string]any{
							"msgtype": "m.text",
							"body":    "> <@ada:example.org> hello!\n\nyes",
							"m.relates_to": map[string]any{
								"m.in_reply_to": map[string]any{"event_id": "$text"},
							},
						}),
						testEvent(t, event.EventMessage, "$thread", ada, 13, nil, map[string]any{
							"msgtype": "m.text", "body": "inside",
							"m.relates_to": map[string]any{
								"rel_type": "m.thread", "event_id": "$text", "is_falling_back": true,
								"m.in_reply_to": map[string]any{"event_id": "$text"},
							},
						}),
						testEvent(t, event.EventReaction, "$react", ada, 14, nil, map[string]any{
							"m.relates_to": map[string]any{"rel_type": "m.annotation", "event_id": "$text", "key": "👍"},
						}),
						testEvent(t, event.CallInvite, "$call", ada, 15, nil, map[string]any{}),
					}}},
				},
			},
		},
	}
	if !client.onSync(context.Background(), resp, "") {
		t.Fatal("sync stopped")
	}
	msgs, err := db.ListMessages("!room:example.org")
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 4 {
		t.Fatalf("messages: %+v", msgs)
	}
	if msgs[0].Body != "hello!" || !msgs[0].Mention || !msgs[0].Edited || msgs[1].Edited {
		t.Fatalf("edited: %+v reply %+v", msgs[0], msgs[1])
	}
	if EditSuffix(true) != " (edited)" || EditSuffix(false) != "" {
		t.Fatal(EditSuffix(true))
	}
	if msgs[1].ReplyTo != "$text" || msgs[1].Body != "yes" {
		t.Fatalf("reply: %+v", msgs[1])
	}
	if msgs[2].ThreadRoot != "$text" || !OnMainTimeline(msgs[0]) || OnMainTimeline(msgs[2]) || !InThread(msgs[2], "$text") {
		t.Fatalf("thread: %+v", msgs[2])
	}
	if msgs[3].Body != "incoming call (unsupported)" {
		t.Fatalf("call: %+v", msgs[3])
	}
	reactions, err := db.Reactions("!room:example.org")
	if err != nil || len(reactions) != 1 || reactions[0].Key != "👍" || reactions[0].TargetID != "$text" {
		t.Fatalf("reactions: %+v %v", reactions, err)
	}
	if got := ReactionSuffix([]ReactionCount{{Key: "👍", N: 1}}); got != "  👍 1" {
		t.Fatal(got)
	}
	unread, err := db.ListUnread()
	if err != nil {
		t.Fatal(err)
	}
	if unread["!room:example.org"].Count != 4 || !unread["!room:example.org"].Highlight {
		t.Fatalf("unread: %+v", unread)
	}
	if !client.onSync(context.Background(), resp, "") {
		t.Fatal("second sync")
	}
	again, err := db.ListUnread()
	if err != nil {
		t.Fatal(err)
	}
	if again["!room:example.org"].Count != 4 {
		t.Fatalf("unread doubled: %+v", again)
	}
}
