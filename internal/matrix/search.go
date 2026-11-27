// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"errors"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
)

// Hit is one search result in the open room.
type Hit struct {
	EventID    string
	Body       string
	InTimeline bool
}

// RoomSearchRequest limits a room-event search to one room.
func RoomSearchRequest(roomID, term string) *mautrix.ReqSearch {
	return &mautrix.ReqSearch{
		SearchTerm: term,
		Filter: &mautrix.FilterPart{
			Rooms: []id.RoomID{id.RoomID(roomID)},
		},
	}
}

// Search runs a room-event search in one room.
func (c *Client) Search(ctx context.Context, roomID, term string) ([]Hit, error) {
	c.mu.Lock()
	mx := c.mx
	c.mu.Unlock()
	if mx == nil {
		return nil, errors.New("not connected")
	}
	resp, err := mx.Search(ctx, RoomSearchRequest(roomID, term))
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, nil
	}
	hits := make([]Hit, 0, len(resp.Results))
	for _, result := range resp.Results {
		if result == nil || result.Event == nil {
			continue
		}
		ev := result.Event
		body := ""
		ev.Type.Class = event.MessageEventType
		if err := ev.Content.ParseRaw(ev.Type); err == nil {
			if msg := ev.Content.AsMessage(); msg != nil && msg.Body != "" {
				body = msg.Body
			}
		}
		if body == "" {
			body = ev.ID.String()
		}
		hits = append(hits, Hit{
			EventID:    ev.ID.String(),
			Body:       body,
			InTimeline: c.db.HasMessage(roomID, ev.ID.String()),
		})
	}
	return hits, nil
}
