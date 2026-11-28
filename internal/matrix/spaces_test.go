// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"strings"
	"testing"

	"github.com/IMetZach/NuriMat/internal/storage"
)

func TestSidebarTree(t *testing.T) {
	rooms := []storage.Room{
		{ID: "!dm", Name: "Ada", Direct: true, LastActivity: 5},
		{ID: "!grp", Name: "Friends", LastActivity: 9},
		{ID: "!space", Name: "Engineering", Space: true, LastActivity: 1},
		{ID: "!sub", Name: "Design", Space: true},
		{ID: "!gen", Name: "general"},
		{ID: "!mock", Name: "mocks"},
		{ID: "!other", Name: "Other", Space: true},
		{ID: "!late", Name: "random"},
	}
	edges := []storage.SpaceChild{
		{SpaceID: "!space", ChildID: "!gen", Order: "1"},
		{SpaceID: "!space", ChildID: "!sub", Order: "2"},
		{SpaceID: "!space", ChildID: "!late"},
		{SpaceID: "!sub", ChildID: "!mock", Order: "1"},
		{SpaceID: "!other", ChildID: "!missing"},
	}
	sidebar := BuildSidebar(rooms, edges)
	if len(sidebar.DMs) != 1 || sidebar.DMs[0].ID != "!dm" {
		t.Fatalf("dms: %+v", sidebar.DMs)
	}
	if len(sidebar.Groups) != 1 || sidebar.Groups[0].ID != "!grp" {
		t.Fatalf("groups: %+v", sidebar.Groups)
	}
	if len(sidebar.Spaces) != 2 || sidebar.Spaces[0].Room.ID != "!space" || sidebar.Spaces[1].Room.ID != "!other" {
		t.Fatalf("spaces: %+v", sidebar.Spaces)
	}
	eng := sidebar.Spaces[0]
	if len(eng.Children) != 3 || eng.Children[0].Room.ID != "!gen" || eng.Children[1].Room.ID != "!sub" || eng.Children[2].Room.ID != "!late" {
		t.Fatalf("children: %+v", eng.Children)
	}
	if len(eng.Children[1].Children) != 1 || eng.Children[1].Children[0].Room.ID != "!mock" {
		t.Fatalf("subspace: %+v", eng.Children[1])
	}

	var text []string
	for _, line := range sidebar.Lines(nil) {
		if line.Kind != LineGap && line.Kind != LineHeader && line.Kind != LineDim {
			text = append(text, line.Text)
		}
	}
	got := strings.Join(text, "\n")
	want := strings.Join([]string{
		"  Ada",
		"  Friends",
		"▼ Engineering",
		"├ general",
		"├ ▼ Design",
		"│ └ mocks",
		"└ random",
		"Other",
	}, "\n")
	if got != want {
		t.Fatalf("tree:\n%s", got)
	}

	folded := sidebar.Lines(map[string]bool{"!sub": true})
	var hidden []string
	for _, line := range folded {
		if line.Kind == LineRoom || line.Kind == LineSpace {
			if line.RoomID == "!space" || line.RoomID == "!sub" || line.RoomID == "!gen" || line.RoomID == "!late" || line.RoomID == "!mock" || line.RoomID == "!other" {
				hidden = append(hidden, line.Text)
			}
		}
	}
	got = strings.Join(hidden, "\n")
	want = strings.Join([]string{
		"▼ Engineering",
		"├ general",
		"├ ▶ Design",
		"└ random",
		"Other",
	}, "\n")
	if got != want {
		t.Fatalf("folded subspace:\n%s", got)
	}
}
