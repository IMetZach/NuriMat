// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"encoding/json"

	"maunium.net/go/mautrix/event"

	"github.com/IMetZach/NuriMat/internal/storage"
)

const accountDataUserEmotes = "im.ponies.user_emotes"

// PackUsable reports that a pack can supply reaction emoji.
// Empty usage means both emoticon and sticker. Sticker-only packs are skipped.
func PackUsable(usage []event.ImagePackUsage) bool {
	if len(usage) == 0 {
		return true
	}
	for _, use := range usage {
		if use == event.ImagePackUsageEmoji {
			return true
		}
	}
	return false
}

func (c *Client) applyImagePack(ev *event.Event) {
	if ev.RoomID == "" {
		return
	}
	ev.Type.Class = event.StateEventType
	if err := ev.Content.ParseRaw(ev.Type); err != nil {
		return
	}
	pack := event.CastOrDefault[event.ImagePackEventContent](&ev.Content)
	stateKey := ""
	if ev.StateKey != nil {
		stateKey = *ev.StateKey
	}
	c.storePack(ev.RoomID.String(), stateKey, pack)
}

func (c *Client) applyUserEmotes(ev *event.Event) {
	var pack event.ImagePackEventContent
	if len(ev.Content.VeryRaw) == 0 {
		return
	}
	if err := json.Unmarshal(ev.Content.VeryRaw, &pack); err != nil {
		return
	}
	c.storePack("", "", &pack)
}

func (c *Client) applyEmoteRooms(ev *event.Event) {
	ev.Type.Class = event.AccountDataEventType
	if err := ev.Content.ParseRaw(ev.Type); err != nil {
		return
	}
	body := event.CastOrDefault[event.ImagePackRoomsEventContent](&ev.Content)
	var rooms []storage.EmoteRoom
	if body != nil && body.Rooms != nil {
		for roomID, keys := range body.Rooms {
			if len(keys) == 0 {
				rooms = append(rooms, storage.EmoteRoom{RoomID: roomID.String()})
				continue
			}
			for stateKey := range keys {
				rooms = append(rooms, storage.EmoteRoom{RoomID: roomID.String(), StateKey: stateKey})
			}
		}
	}
	_ = c.db.ReplaceEmoteRooms(rooms)
}

func (c *Client) storePack(roomID, stateKey string, pack *event.ImagePackEventContent) {
	if pack == nil || !PackUsable(pack.Metadata.Usage) {
		_ = c.db.ReplacePack(roomID, stateKey, nil)
		return
	}
	images := make([]storage.PackImage, 0, len(pack.Images))
	for shortcode, image := range pack.Images {
		if shortcode == "" || image == nil {
			continue
		}
		images = append(images, storage.PackImage{
			RoomID:    roomID,
			StateKey:  stateKey,
			Shortcode: shortcode,
			Body:      image.Body,
		})
	}
	_ = c.db.ReplacePack(roomID, stateKey, images)
}
