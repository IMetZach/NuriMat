// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"errors"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
)

func (c *Client) applyPresence(ev *event.Event) {
	if ev == nil {
		return
	}
	ev.Type.Class = event.EphemeralEventType
	if err := ev.Content.ParseRaw(ev.Type); err != nil {
		return
	}
	body := ev.Content.AsPresence()
	user := ev.Sender.String()
	if user == "" {
		return
	}
	_ = c.db.SetPresence(user, string(body.Presence))
}

// SetPresence sets this account's presence.
func (c *Client) SetPresence(ctx context.Context, presence string) error {
	c.mu.Lock()
	mx := c.mx
	user := c.userID
	c.mu.Unlock()
	if mx == nil {
		return errors.New("not connected")
	}
	err := mx.SetPresence(ctx, mautrix.ReqPresence{Presence: event.Presence(presence)})
	if err != nil {
		return err
	}
	_ = c.db.SetPresence(user, presence)
	c.emit(UIEvent{Kind: EventSynced})
	return nil
}

// PresenceMark is the sidebar glyph for a presence value.
func PresenceMark(presence string) string {
	switch presence {
	case string(event.PresenceOnline):
		return "● "
	case string(event.PresenceUnavailable):
		return "○ "
	case string(event.PresenceOffline):
		return "· "
	default:
		return "  "
	}
}
