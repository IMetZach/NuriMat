// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"strings"

	"maunium.net/go/mautrix/event"

	"github.com/IMetZach/NuriMat/internal/storage"
)

func (c *Client) storeEdit(ev *event.Event, msg *event.MessageEventContent) {
	target := msg.RelatesTo.GetReplaceID().String()
	if target == "" || ev.RoomID == "" {
		return
	}
	body, formatted := editBody(msg)
	_ = c.db.SaveEdit(storage.Edit{
		RoomID:    ev.RoomID.String(),
		TargetID:  target,
		Body:      body,
		Formatted: formatted,
		Timestamp: eventTime(ev),
	})
	c.grabURLs(ev.RoomID.String(), body)
}

func editBody(msg *event.MessageEventContent) (string, string) {
	if msg.NewContent != nil {
		body := msg.NewContent.Body
		if body == "" {
			body = string(msg.NewContent.MsgType)
		}
		formatted := ""
		if msg.NewContent.Format == event.FormatHTML {
			formatted = msg.NewContent.FormattedBody
		}
		return body, formatted
	}
	body := strings.TrimPrefix(msg.Body, "* ")
	return body, ""
}
