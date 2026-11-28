// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import "testing"

func TestAddDirectRoom(t *testing.T) {
	got := AddDirectRoom(nil, "@ada:example.org", "!dm:example.org")
	got = AddDirectRoom(got, "@ada:example.org", "!dm:example.org")
	if len(got["@ada:example.org"]) != 1 {
		t.Fatal(got)
	}
	got = RemoveDirectRoom(got, "!dm:example.org")
	if len(got) != 0 {
		t.Fatal(got)
	}
}
