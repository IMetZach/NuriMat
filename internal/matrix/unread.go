// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"strings"

	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
)

// MentionsUser reports whether a message pings this account or the whole room.
func MentionsUser(msg *event.MessageEventContent, self, body string) bool {
	if self == "" || msg == nil {
		return false
	}
	if msg.Mentions != nil && (msg.Mentions.Room || msg.Mentions.Has(id.UserID(self))) {
		return true
	}
	if strings.Contains(body, self) || strings.Contains(body, "@room") {
		return true
	}
	return false
}

func (c *Client) noteUnread(roomID, sender, self string, mention, live bool) {
	if !live || roomID == "" || sender == "" || sender == self {
		return
	}
	_ = c.db.AddUnread(roomID, mention)
}
