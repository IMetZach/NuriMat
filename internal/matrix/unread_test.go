// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"path/filepath"
	"testing"

	"maunium.net/go/mautrix/event"

	"github.com/IMetZach/NuriMat/internal/storage"
)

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

func TestMentionsRoom(t *testing.T) {
	if !MentionsUser(&event.MessageEventContent{Mentions: &event.Mentions{Room: true}}, "@me:example.org", "hi") {
		t.Fatal("room mention")
	}
}
