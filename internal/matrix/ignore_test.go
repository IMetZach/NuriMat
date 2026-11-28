// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import "testing"

func TestHideSender(t *testing.T) {
	ignored := map[string]bool{"@ada:example.org": true}
	if !HideSender("@ada:example.org", "@me:example.org", ignored) {
		t.Fatal("ignored sender should be hidden")
	}
	if HideSender("@me:example.org", "@me:example.org", ignored) {
		t.Fatal("own messages stay visible")
	}
	if HideSender("@bea:example.org", "@me:example.org", ignored) {
		t.Fatal("other senders stay visible")
	}
}
