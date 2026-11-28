// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import "testing"

func TestVisibleAt(t *testing.T) {
	if !VisibleAt("shared", 5, 0, 0) || !VisibleAt("world_readable", 5, 0, 0) {
		t.Fatal("shared history is visible")
	}
	if VisibleAt("joined", 5, 0, 0) || VisibleAt("joined", 5, 10, 0) {
		t.Fatal("joined history needs a known join and a later event")
	}
	if !VisibleAt("joined", 10, 10, 0) {
		t.Fatal("events from the join onward stay")
	}
	if VisibleAt("invited", 4, 10, 5) || !VisibleAt("invited", 5, 10, 5) {
		t.Fatal("invited history starts at the invite")
	}
}
