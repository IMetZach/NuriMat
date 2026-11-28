// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import "testing"

func TestMediaNames(t *testing.T) {
	if msgtypeFor("cat.png", "application/octet-stream") != "m.image" {
		t.Fatal(msgtypeFor("cat.png", "application/octet-stream"))
	}
	if msgtypeFor("note.bin", "audio/ogg") != "m.audio" || msgtypeFor("clip.bin", "video/mp4") != "m.video" {
		t.Fatal("content type")
	}
	if safeFileName("../etc/passwd") != "passwd" {
		t.Fatal(safeFileName("../etc/passwd"))
	}
}
