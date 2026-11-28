// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"testing"

	"maunium.net/go/mautrix/id"
)

func TestRoomSearchRequest(t *testing.T) {
	req := RoomSearchRequest("!room:example.org", "hello")
	if req.SearchTerm != "hello" || req.Filter == nil || len(req.Filter.Rooms) != 1 || req.Filter.Rooms[0] != id.RoomID("!room:example.org") {
		t.Fatalf("request %+v", req.Filter)
	}
}
