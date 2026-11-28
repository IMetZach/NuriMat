// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"errors"
	"strconv"

	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"

	"github.com/IMetZach/NuriMat/internal/storage"
)

// Favourite reports the m.favourite tag. The sidebar draws it as a diamond.
func Favourite(room storage.Room) bool {
	return room.Tag == string(event.RoomTagFavourite)
}

// DisplayLabel is the sidebar and title text, including tag prefixes.
// Favourite is not a word here. The view draws that mark itself.
func DisplayLabel(room storage.Room) string {
	label := RoomLabel(room)
	if room.Notice {
		label = "notice " + label
	}
	if room.Tag == string(event.RoomTagLowPriority) {
		label = "low " + label
	}
	return label
}

// WithRoomTags copies favourite, low-priority, and server-notice marks onto rooms.
func WithRoomTags(rooms []storage.Room, tags []storage.RoomTag) []storage.Room {
	type marks struct {
		tag    string
		notice bool
	}
	byID := map[string]marks{}
	for _, tag := range tags {
		mark := byID[tag.RoomID]
		switch tag.Tag {
		case string(event.RoomTagServerNotice):
			mark.notice = true
		case string(event.RoomTagFavourite):
			mark.tag = string(event.RoomTagFavourite)
		case string(event.RoomTagLowPriority):
			if mark.tag != string(event.RoomTagFavourite) {
				mark.tag = string(event.RoomTagLowPriority)
			}
		}
		byID[tag.RoomID] = mark
	}
	out := append([]storage.Room(nil), rooms...)
	for i := range out {
		mark := byID[out[i].ID]
		out[i].Tag = mark.tag
		out[i].Notice = mark.notice
	}
	return out
}

func (c *Client) applyTags(ev *event.Event) {
	if ev.RoomID == "" {
		return
	}
	ev.Type.Class = event.AccountDataEventType
	if err := ev.Content.ParseRaw(ev.Type); err != nil {
		return
	}
	parsed := ev.Content.AsTag()
	if parsed == nil {
		return
	}
	var tags []storage.RoomTag
	for name, meta := range parsed.Tags {
		order, _ := strconv.ParseFloat(meta.Order.String(), 64)
		tags = append(tags, storage.RoomTag{RoomID: ev.RoomID.String(), Tag: string(name), Order: order})
	}
	_ = c.db.ReplaceRoomTags(ev.RoomID.String(), tags)
}

// SetFavourite marks the room m.favourite and clears low priority.
func (c *Client) SetFavourite(ctx context.Context, roomID string) error {
	return c.setTag(ctx, roomID, event.RoomTagFavourite, event.RoomTagLowPriority)
}

// SetLowPriority marks the room m.lowpriority and clears favourite.
func (c *Client) SetLowPriority(ctx context.Context, roomID string) error {
	return c.setTag(ctx, roomID, event.RoomTagLowPriority, event.RoomTagFavourite)
}

// ClearTag removes favourite and low priority from the room.
func (c *Client) ClearTag(ctx context.Context, roomID string) error {
	c.mu.Lock()
	mx := c.mx
	c.mu.Unlock()
	if mx == nil {
		return errors.New("not connected")
	}
	room := id.RoomID(roomID)
	_ = mx.RemoveTag(ctx, room, event.RoomTagFavourite)
	_ = mx.RemoveTag(ctx, room, event.RoomTagLowPriority)
	tags, err := c.db.ListRoomTags()
	if err != nil {
		return err
	}
	var keep []storage.RoomTag
	for _, tag := range tags {
		if tag.RoomID == roomID && (tag.Tag == string(event.RoomTagFavourite) || tag.Tag == string(event.RoomTagLowPriority)) {
			continue
		}
		if tag.RoomID == roomID {
			keep = append(keep, tag)
		}
	}
	return c.db.ReplaceRoomTags(roomID, keep)
}

func (c *Client) setTag(ctx context.Context, roomID string, set, clear event.RoomTag) error {
	c.mu.Lock()
	mx := c.mx
	c.mu.Unlock()
	if mx == nil {
		return errors.New("not connected")
	}
	room := id.RoomID(roomID)
	_ = mx.RemoveTag(ctx, room, clear)
	if err := mx.AddTag(ctx, room, set, 0); err != nil {
		return err
	}
	tags, err := c.db.ListRoomTags()
	if err != nil {
		return err
	}
	var keep []storage.RoomTag
	for _, tag := range tags {
		if tag.RoomID != roomID || tag.Tag == string(clear) || tag.Tag == string(set) {
			if tag.RoomID != roomID {
				continue
			}
			continue
		}
		keep = append(keep, tag)
	}
	keep = append(keep, storage.RoomTag{RoomID: roomID, Tag: string(set)})
	return c.db.ReplaceRoomTags(roomID, keep)
}
