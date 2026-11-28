// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/IMetZach/NuriMat/internal/storage"
)

func TestRenderLine(t *testing.T) {
	if got := RenderLine("Ada", "hello", "m.text"); got != "Ada: hello" {
		t.Fatal(got)
	}
	if got := RenderLine("Ada", "waves", "m.emote"); got != "* Ada waves" {
		t.Fatal(got)
	}
	if got := RenderLine("Ada", "bots are here", "m.notice"); got != "[notice] Ada: bots are here" {
		t.Fatal(got)
	}
	if got := RenderLine("Ada", "[encrypted]", "m.room.encrypted"); got != "Ada: [encrypted]" {
		t.Fatal(got)
	}
}

func TestOutgoing(t *testing.T) {
	kind, body := Outgoing("hello")
	if kind != "m.text" || body != "hello" {
		t.Fatalf("%s %q", kind, body)
	}
	kind, body = Outgoing("/me waves")
	if kind != "m.emote" || body != "waves" {
		t.Fatalf("%s %q", kind, body)
	}
	kind, body = Outgoing("/notice maintenance")
	if kind != "m.notice" || body != "maintenance" {
		t.Fatalf("%s %q", kind, body)
	}
}

func TestUpgradedRoomRefusesSend(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "nurimat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	client := New(db, nil, "nurimat")
	if err := db.SetSuccessor("!old:example.org", "!new:example.org"); err != nil {
		t.Fatal(err)
	}
	err = client.Send(context.Background(), "!old:example.org", "hello")
	if err == nil || err.Error() != "this room was upgraded to !new:example.org" {
		t.Fatal(err)
	}
}
