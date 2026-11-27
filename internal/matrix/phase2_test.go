// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"

	"gitlab.com/nurinet/nurimat/internal/storage"
)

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

func TestBackfillDoesNotUnread(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "nurimat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	client := New(db, nil, "nurimat")
	client.userID = "@me:example.org"
	ev := testEvent(t, event.EventMessage, "$old", "@ada:example.org", 1, nil, map[string]string{"msgtype": "m.text", "body": "old"})
	ev.RoomID = "!room:example.org"
	client.applyOne(ev, "@me:example.org", false, false)
	unread, err := db.ListUnread()
	if err != nil {
		t.Fatal(err)
	}
	if len(unread) != 0 {
		t.Fatal(unread)
	}
}

func TestQuoteAndHTML(t *testing.T) {
	if got := Quote("Ada", "hello\nthere", "yes"); got != "↩ Ada: hello there — yes" {
		t.Fatal(got)
	}
	got := InlineHTML(`<mx-reply><b>old</b></mx-reply><b>yes</b> <i>now</i> <code>x</code> <blockquote>quoted</blockquote>`)
	if strings.Contains(got, "old") || strings.Contains(got, "<b>") || !strings.Contains(got, "yes") || !strings.Contains(got, "`x`") || !strings.Contains(got, "│ quoted") {
		t.Fatal(got)
	}
	if !MentionsUser(&event.MessageEventContent{Mentions: &event.Mentions{Room: true}}, "@me:example.org", "hi") {
		t.Fatal("room mention")
	}
}

func TestMediaNames(t *testing.T) {
	if msgtypeFor("cat.png", "application/octet-stream") != "m.image" {
		t.Fatal(msgtypeFor("cat.png", "application/octet-stream"))
	}
	if msgtypeFor("note.bin", "audio/ogg") != "m.audio" || msgtypeFor("clip.bin", "video/mp4") != "m.video" {
		t.Fatal("content type")
	}
	if safeFileName("../etc/passwd") != "passwd" {
		t.Fatal(safeFileName("../etc/passwd"))
	}
}
