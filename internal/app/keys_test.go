// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package app

import "testing"

func TestDecodeCtrlShiftB(t *testing.T) {
	for _, body := range []string{"98;6u", "27;6;98~"} {
		got, ok := decodeCSIBody(body)
		if !ok || got != "ctrl+shift+b" {
			t.Fatalf("%s -> %q ok=%v", body, got, ok)
		}
	}
	got, ok := chordFromCSIString("?CSI107;9u?")
	if !ok || got != "super+k" {
		t.Fatalf("super+k: %q ok=%v", got, ok)
	}
}
