// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"path/filepath"
	"testing"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"

	"gitlab.com/nurinet/nurimat/internal/storage"
)

func TestVisibleAt(t *testing.T) {
	if !VisibleAt("shared", 5, 0, 0) || !VisibleAt("world_readable", 5, 0, 0) {
		t.Fatal("shared history is visible")
	}
	if VisibleAt("joined", 5, 0, 0) || VisibleAt("joined", 5, 10, 0) {
		t.Fatal("joined history needs a known join and a later event")
	}
	if !VisibleAt("joined", 10, 10, 0) {
		t.Fatal("events from the join onward stay")
	}
	if VisibleAt("invited", 4, 10, 5) || !VisibleAt("invited", 5, 10, 5) {
		t.Fatal("invited history starts at the invite")
	}
}

func TestPowerChecks(t *testing.T) {
	p := storage.Power{UsersDefault: 0, EventsDefault: 0, Invite: 0, Kick: 50, Ban: 50, Redact: 50, Users: map[string]int{"@mod:example.org": 50}}
	if !CanInvite(p, "@ada:example.org") {
		t.Fatal("default invite is open")
	}
	if CanKick(p, "@ada:example.org", "@bob:example.org") || !CanKick(p, "@mod:example.org", "@ada:example.org") {
		t.Fatal("kick")
	}
	if CanKick(p, "@mod:example.org", "@mod:example.org") {
		t.Fatal("cannot kick an equal level")
	}
	if !CanRedact(p, "@ada:example.org", "@ada:example.org") {
		t.Fatal("own message at events_default")
	}
	if CanRedact(p, "@ada:example.org", "@bob:example.org") || !CanRedact(p, "@mod:example.org", "@bob:example.org") {
		t.Fatal("redact others")
	}
}

func TestLines(t *testing.T) {
	if PresenceMark("online") != "● " || PresenceMark("unavailable") != "○ " || PresenceMark("offline") != "· " {
		t.Fatal(PresenceMark("online"), PresenceMark("unavailable"), PresenceMark("offline"))
	}
	if TypingLine(nil) != "" || TypingLine([]string{"Ada"}) != "Ada is typing" || TypingLine([]string{"Ada", "Bob"}) != "Ada and Bob are typing" {
		t.Fatal(TypingLine([]string{"Ada", "Bob"}))
	}
	if TypingLine([]string{"Ada", "Bob", "Cam"}) != "Ada, Bob, and others are typing" {
		t.Fatal(TypingLine([]string{"Ada", "Bob", "Cam"}))
	}
	if ReceiptSuffix(nil) != "" || ReceiptSuffix([]string{"Ada"}) != " · read by Ada" {
		t.Fatal(ReceiptSuffix([]string{"Ada"}))
	}
}

func TestAddDirectRoom(t *testing.T) {
	got := AddDirectRoom(nil, "@ada:example.org", "!dm:example.org")
	got = AddDirectRoom(got, "@ada:example.org", "!dm:example.org")
	if len(got["@ada:example.org"]) != 1 {
		t.Fatal(got)
	}
	got = RemoveDirectRoom(got, "!dm:example.org")
	if len(got) != 0 {
		t.Fatal(got)
	}
}

func TestUpgradedRoomRefusesSend(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "nurimat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	client := New(db, nil, "nurimat")
	if err := db.SetSuccessor("!old:example.org", "!new:example.org"); err != nil {
		t.Fatal(err)
	}
	err = client.Send(context.Background(), "!old:example.org", "hello")
	if err == nil || err.Error() != "this room was upgraded to !new:example.org" {
		t.Fatal(err)
	}
}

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

func TestSyncPhase1State(t *testing.T) {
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
