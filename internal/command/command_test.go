// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package command

import "testing"

func TestRegistryReplaceAndFilter(t *testing.T) {
	reg := NewRegistry()
	reg.Register(Command{ID: "join", Title: "Join room", Description: "Join a room by id or alias", Aliases: []string{"enter"}})
	reg.Register(Command{ID: "kick", Title: "Kick", Description: "Remove a user from the open room"})
	reg.Register(Command{ID: "join", Title: "Join", Description: "Join a room by id or alias"})
	if len(reg.All()) != 2 {
		t.Fatalf("len %d", len(reg.All()))
	}
	got, ok := reg.Get("join")
	if !ok || got.Title != "Join" {
		t.Fatalf("replaced: %+v %v", got, ok)
	}
	if _, ok := reg.Get("missing"); ok {
		t.Fatal("missing id")
	}
	if len(reg.Filter("")) != 2 || len(reg.Filter("   ")) != 2 {
		t.Fatal("empty query")
	}
	found := reg.Filter("kick")
	if len(found) != 1 || found[0].ID != "kick" {
		t.Fatalf("filter: %+v", found)
	}
	found = reg.Filter("alias")
	if len(found) != 1 || found[0].ID != "join" {
		t.Fatalf("description: %+v", found)
	}
}
