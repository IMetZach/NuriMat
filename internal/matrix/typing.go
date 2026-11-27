// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"errors"
	"strings"
	"time"

	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
)

func (c *Client) applyTyping(ev *event.Event) {
	ev.Type.Class = event.EphemeralEventType
	if err := ev.Content.ParseRaw(ev.Type); err != nil || ev.RoomID == "" {
		return
	}
	body := ev.Content.AsTyping()
	users := make([]string, 0, len(body.UserIDs))
	for _, user := range body.UserIDs {
		users = append(users, user.String())
	}
	c.mu.Lock()
	if c.typingUsers == nil {
		c.typingUsers = map[string][]string{}
	}
	c.typingUsers[ev.RoomID.String()] = users
	c.mu.Unlock()
}

// TypingUsers returns the user ids currently typing in a room.
func (c *Client) TypingUsers(roomID string) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	src := c.typingUsers[roomID]
	out := make([]string, len(src))
	copy(out, src)
	return out
}

// SetTyping announces that this account is typing in a room.
func (c *Client) SetTyping(ctx context.Context, roomID string, typing bool) error {
	c.mu.Lock()
	mx := c.mx
	c.mu.Unlock()
	if mx == nil {
		return errors.New("not connected")
	}
	_, err := mx.UserTyping(ctx, id.RoomID(roomID), typing, 4*time.Second)
	return err
}

// TypingLine is the status sentence for the users who are typing.
func TypingLine(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0] + " is typing"
	case 2:
		return names[0] + " and " + names[1] + " are typing"
	default:
		return names[0] + ", " + names[1] + ", and others are typing"
	}
}

// ReceiptSuffix is the read marker appended to a message line.
func ReceiptSuffix(names []string) string {
	if len(names) == 0 {
		return ""
	}
	return " · read by " + strings.Join(names, ", ")
}
