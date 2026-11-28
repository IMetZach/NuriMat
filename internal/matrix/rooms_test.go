// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"testing"

	"github.com/IMetZach/NuriMat/internal/storage"
)

func TestAssignBandsAndRecency(t *testing.T) {
	rooms := []storage.Room{
		{ID: "!a:example.org", Name: "Ada", LastActivity: 1},
		{ID: "!b:example.org", Name: "General", LastActivity: 5},
		{ID: "!c:example.org", Name: "Carol", LastActivity: 3},
	}
	direct := map[string][]string{
		"@bob:example.org": {"!a:example.org", "!c:example.org"},
	}
	dms, groups := AssignBands(rooms, direct)
	if len(dms) != 2 || dms[0].ID != "!c:example.org" || dms[1].ID != "!a:example.org" {
		t.Fatalf("dms: %+v", dms)
	}
	if len(groups) != 1 || groups[0].ID != "!b:example.org" {
		t.Fatalf("groups: %+v", groups)
	}
	if dms[0].Direct != true || groups[0].Direct != false {
		t.Fatal("direct flags")
	}
}

func TestWithDMNames(t *testing.T) {
	rooms := []storage.Room{
		{ID: "!dm:example.org", Name: "!dm:example.org", Direct: true},
		{ID: "!named:example.org", Name: "Project", Direct: true},
		{ID: "!group:example.org", Name: "!group:example.org"},
	}
	members := []storage.Member{
		{RoomID: "!dm:example.org", UserID: "@me:example.org", DisplayName: "Me", Membership: "join"},
		{RoomID: "!dm:example.org", UserID: "@ada:example.org", DisplayName: "Ada Lovelace", Membership: "join"},
		{RoomID: "!dm:example.org", UserID: "@old:example.org", DisplayName: "Old", Membership: "leave"},
		{RoomID: "!named:example.org", UserID: "@bea:example.org", DisplayName: "Bea", Membership: "join"},
		{RoomID: "!group:example.org", UserID: "@cy:example.org", DisplayName: "Cy", Membership: "join"},
	}
	got := WithDMNames(rooms, "@me:example.org", members)
	if got[0].Name != "Ada Lovelace" {
		t.Fatalf("dm name %q", got[0].Name)
	}
	if got[1].Name != "Project" {
		t.Fatalf("explicit name %q", got[1].Name)
	}
	if got[2].Name != "!group:example.org" {
		t.Fatalf("group name %q", got[2].Name)
	}
}

func TestSenderLabel(t *testing.T) {
	if got := SenderLabel("Ada Lovelace", "@ada:example.org"); got != "Ada Lovelace" {
		t.Fatal(got)
	}
	if got := SenderLabel("  ", "@ada:example.org"); got != "ada" {
		t.Fatal(got)
	}
	if got := Localpart("@ada:example.org"); got != "ada" {
		t.Fatal(got)
	}
}
