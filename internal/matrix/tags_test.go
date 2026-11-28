// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"strings"
	"testing"

	"github.com/IMetZach/NuriMat/internal/storage"
)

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
