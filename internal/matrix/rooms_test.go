// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"testing"

	"gitlab.com/nurinet/nurimat/internal/storage"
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
