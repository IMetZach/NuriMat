// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"errors"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/id"
)

// Backfill loads an earlier page of a room and drops events the history visibility hides.
func (c *Client) Backfill(ctx context.Context, roomID string) error {
	c.mu.Lock()
	mx := c.mx
	user := c.userID
	c.mu.Unlock()
	if mx == nil {
		return errors.New("not connected")
	}
	room, err := c.db.Room(roomID)
	if err != nil {
		return err
	}
	if room.PrevBatch == "" {
		return errors.New("no earlier history")
	}
	joinedTS := c.joinedTS(roomID, user)
	resp, err := mx.Messages(ctx, id.RoomID(roomID), room.PrevBatch, "", mautrix.DirectionBackward, nil, 30)
	if err != nil {
		return err
	}
	for _, ev := range resp.Chunk {
		if ev == nil {
			continue
		}
		ev.RoomID = id.RoomID(roomID)
		if ev.Timestamp > 0 && !VisibleAt(room.HistoryVisibility, ev.Timestamp, joinedTS, 0) {
			continue
		}
		c.applyOne(ev, user, false, false)
	}
	next := resp.End
	if next == "" || next == room.PrevBatch {
		next = ""
	}
	if err := c.db.SetPrevBatch(roomID, next); err != nil {
		return err
	}
	c.emit(UIEvent{Kind: EventSynced})
	return nil
}

func (c *Client) joinedTS(roomID, userID string) int64 {
	members, err := c.db.ListJoined(roomID)
	if err != nil {
		return 0
	}
	for _, member := range members {
		if member.UserID == userID {
			return member.JoinedTS
		}
	}
	return 0
}
