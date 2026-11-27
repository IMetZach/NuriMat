// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"strings"
	"testing"

	"maunium.net/go/mautrix/id"

	"gitlab.com/nurinet/nurimat/internal/storage"
)

func TestHideSender(t *testing.T) {
	ignored := map[string]bool{"@ada:example.org": true}
	if !HideSender("@ada:example.org", "@me:example.org", ignored) {
		t.Fatal("ignored sender should be hidden")
	}
	if HideSender("@me:example.org", "@me:example.org", ignored) {
		t.Fatal("own messages stay visible")
	}
	if HideSender("@bea:example.org", "@me:example.org", ignored) {
		t.Fatal("other senders stay visible")
	}
}

func TestTagSortAndNotice(t *testing.T) {
	rooms := []storage.Room{
		{ID: "!low", Name: "Low", LastActivity: 9},
		{ID: "!fav", Name: "Fav", LastActivity: 1},
		{ID: "!mid", Name: "Mid", LastActivity: 5},
		{ID: "!notice", Name: "Ops", LastActivity: 3},
		{ID: "!dm", Name: "Ada", Direct: true, LastActivity: 4},
	}
	tagged := WithRoomTags(rooms, []storage.RoomTag{
		{RoomID: "!fav", Tag: "m.favourite"},
		{RoomID: "!low", Tag: "m.lowpriority"},
		{RoomID: "!notice", Tag: "m.server_notice"},
	})
	sidebar := BuildSidebar(tagged, nil)
	if len(sidebar.Groups) != 4 {
		t.Fatalf("groups: %+v", sidebar.Groups)
	}
	if sidebar.Groups[0].ID != "!fav" || sidebar.Groups[1].ID != "!mid" || sidebar.Groups[2].ID != "!notice" || sidebar.Groups[3].ID != "!low" {
		t.Fatalf("order: %s %s %s %s", sidebar.Groups[0].ID, sidebar.Groups[1].ID, sidebar.Groups[2].ID, sidebar.Groups[3].ID)
	}
	var notice, fav string
	for _, line := range sidebar.Lines(nil) {
		if line.RoomID == "!notice" {
			notice = line.Text
		}
		if line.RoomID == "!fav" {
			fav = line.Text
		}
	}
	if !strings.Contains(notice, "notice Ops") {
		t.Fatalf("notice line %q", notice)
	}
	if strings.Contains(fav, "fav ") {
		t.Fatalf("favourite word still on the line: %q", fav)
	}
	if len(sidebar.DMs) != 1 || sidebar.DMs[0].ID != "!dm" {
		t.Fatalf("dm moved: %+v", sidebar.DMs)
	}
}

func TestRoomSearchRequest(t *testing.T) {
	req := RoomSearchRequest("!room:example.org", "hello")
	if req.SearchTerm != "hello" || req.Filter == nil || len(req.Filter.Rooms) != 1 || req.Filter.Rooms[0] != id.RoomID("!room:example.org") {
		t.Fatalf("request %+v", req.Filter)
	}
}

func TestSSOURL(t *testing.T) {
	got := SSOURL("https://matrix.example.org/", "http://127.0.0.1:9/callback")
	if !strings.Contains(got, "https://matrix.example.org/_matrix/client/v3/login/sso/redirect?redirectUrl=") {
		t.Fatal(got)
	}
	if !strings.Contains(got, "127.0.0.1") {
		t.Fatal(got)
	}
}
