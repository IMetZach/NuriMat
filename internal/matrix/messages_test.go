// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import "testing"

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
