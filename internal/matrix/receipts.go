// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"errors"

	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
)

func (c *Client) applyReceipts(ev *event.Event) {
	ev.Type.Class = event.EphemeralEventType
	if err := ev.Content.ParseRaw(ev.Type); err != nil || ev.RoomID == "" {
		return
	}
	body := ev.Content.AsReceipt()
	if body == nil {
		return
	}
	for eventID, receipts := range *body {
		read := receipts[event.ReceiptTypeRead]
		for userID := range read {
			_ = c.db.SetReceipt(ev.RoomID.String(), userID.String(), eventID.String())
		}
	}
}

// SendReceipt marks an event as read.
func (c *Client) SendReceipt(ctx context.Context, roomID, eventID string) error {
	c.mu.Lock()
	mx := c.mx
	c.mu.Unlock()
	if mx == nil {
		return errors.New("not connected")
	}
	if eventID == "" {
		return nil
	}
	err := mx.MarkRead(ctx, id.RoomID(roomID), id.EventID(eventID))
	if err != nil {
		return err
	}
	return nil
}
