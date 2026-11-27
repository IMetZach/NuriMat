// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"errors"

	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
)

// HideSender reports that a timeline event from sender should stay out of the buffer.
func HideSender(sender, self string, ignored map[string]bool) bool {
	return sender != "" && sender != self && ignored[sender]
}

func (c *Client) skipIgnored(sender, self string) bool {
	return sender != "" && sender != self && c.db.IsIgnored(sender)
}

func (c *Client) applyIgnored(ev *event.Event) {
	ev.Type.Class = event.AccountDataEventType
	if err := ev.Content.ParseRaw(ev.Type); err != nil {
		return
	}
	list := ev.Content.AsIgnoredUserList()
	if list == nil {
		return
	}
	ids := make([]string, 0, len(list.IgnoredUsers))
	for user := range list.IgnoredUsers {
		if user != "" {
			ids = append(ids, user.String())
		}
	}
	_ = c.db.SetIgnored(ids)
}

// Ignore adds a user to m.ignored_user_list.
func (c *Client) Ignore(ctx context.Context, userID string) error {
	return c.writeIgnored(ctx, userID, true)
}

// Unignore removes a user from m.ignored_user_list.
func (c *Client) Unignore(ctx context.Context, userID string) error {
	return c.writeIgnored(ctx, userID, false)
}

func (c *Client) writeIgnored(ctx context.Context, userID string, add bool) error {
	userID = id.UserID(userID).String()
	if userID == "" {
		return nil
	}
	c.mu.Lock()
	mx := c.mx
	c.mu.Unlock()
	if mx == nil {
		return errors.New("not connected")
	}
	current, err := c.db.ListIgnored()
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	var ids []string
	for _, existing := range current {
		if existing == userID && !add {
			continue
		}
		if seen[existing] {
			continue
		}
		seen[existing] = true
		ids = append(ids, existing)
	}
	if add && !seen[userID] {
		ids = append(ids, userID)
	}
	body := &event.IgnoredUserListEventContent{IgnoredUsers: map[id.UserID]event.IgnoredUser{}}
	for _, existing := range ids {
		body.IgnoredUsers[id.UserID(existing)] = event.IgnoredUser{}
	}
	if err := mx.SetAccountData(ctx, event.AccountDataIgnoredUserList.Type, body); err != nil {
		return err
	}
	return c.db.SetIgnored(ids)
}
