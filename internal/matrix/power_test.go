// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"testing"

	"github.com/IMetZach/NuriMat/internal/storage"
)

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
