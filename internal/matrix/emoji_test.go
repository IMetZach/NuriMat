// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"testing"

	"maunium.net/go/mautrix/event"

	"github.com/IMetZach/NuriMat/internal/storage"
)

func TestPackUsable(t *testing.T) {
	if !PackUsable(nil) {
		t.Fatal("empty usage is an emoji pack")
	}
	if !PackUsable([]event.ImagePackUsage{event.ImagePackUsageEmoji, event.ImagePackUsageSticker}) {
		t.Fatal("emoticon usage is usable")
	}
	if PackUsable([]event.ImagePackUsage{event.ImagePackUsageSticker}) {
		t.Fatal("sticker-only pack should be skipped")
	}
}

func TestEmojiChoicesOrderAndFilter(t *testing.T) {
	images := []storage.PackImage{
		{RoomID: "!other", StateKey: "p", Shortcode: "other", Body: "elsewhere"},
		{RoomID: "!room", StateKey: "a", Shortcode: "blob", Body: "blobcat"},
		{RoomID: "", StateKey: "", Shortcode: "blob", Body: "personal"},
		{RoomID: "!extra", StateKey: "pack", Shortcode: "wave", Body: "wave"},
	}
	enabled := []storage.EmoteRoom{{RoomID: "!extra", StateKey: "pack"}}
	got := EmojiChoices(images, "!room", enabled, "")
	if len(got) < 2 || got[0].Key != ":blob:" || got[1].Key != ":wave:" {
		t.Fatalf("custom order: %+v", got[:min(4, len(got))])
	}
	if got[0].Label != ":blob:  blobcat" {
		t.Fatalf("open room shortcode wins: %q", got[0].Label)
	}
	for _, choice := range got {
		if choice.Key == ":other:" {
			t.Fatal("unenabled pack was listed")
		}
	}
	filtered := EmojiChoices(images, "!room", enabled, "thumb")
	if len(filtered) == 0 || filtered[0].Key != "👍" {
		t.Fatalf("unicode filter: %+v", filtered)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
