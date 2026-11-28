// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"maunium.net/go/mautrix/event"

	"github.com/IMetZach/NuriMat/internal/storage"
)

func (c *Client) storeCall(ev *event.Event, self string, live bool) {
	if ev.ID == "" || ev.RoomID == "" || ev.Type.Type != event.CallInvite.Type {
		return
	}
	fresh := !c.db.HasMessage(ev.RoomID.String(), ev.ID.String())
	_ = c.db.UpsertMessage(storage.Message{
		RoomID:    ev.RoomID.String(),
		EventID:   ev.ID.String(),
		Sender:    ev.Sender.String(),
		Body:      "incoming call (unsupported)",
		MsgType:   event.CallInvite.Type,
		Timestamp: eventTime(ev),
	})
	if fresh {
		c.noteUnread(ev.RoomID.String(), ev.Sender.String(), self, false, live)
	}
}
