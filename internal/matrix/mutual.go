// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"errors"

	"maunium.net/go/mautrix/id"

	"github.com/IMetZach/NuriMat/internal/storage"
)

// MutualRooms returns rooms shared with another user, labeled like the sidebar.
func (c *Client) MutualRooms(ctx context.Context, userID string) ([]storage.Room, error) {
	c.mu.Lock()
	mx := c.mx
	c.mu.Unlock()
	if mx == nil {
		return nil, errors.New("not connected")
	}
	resp, err := mx.GetMutualRooms(ctx, id.UserID(userID))
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, nil
	}
	rooms, err := c.db.ListRooms()
	if err != nil {
		return nil, err
	}
	byID := map[string]storage.Room{}
	for _, room := range rooms {
		byID[room.ID] = room
	}
	var out []storage.Room
	for _, roomID := range resp.Joined {
		room, ok := byID[roomID.String()]
		if !ok {
			room = storage.Room{ID: roomID.String(), Name: roomID.String()}
		}
		out = append(out, room)
	}
	return out, nil
}
