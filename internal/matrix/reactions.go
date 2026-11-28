// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"errors"
	"strings"

	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"

	"github.com/IMetZach/NuriMat/internal/storage"
)

func (c *Client) applyReaction(ev *event.Event) {
	if ev.ID == "" || ev.RoomID == "" || c.skipIgnored(ev.Sender.String(), c.UserID()) {
		return
	}
	ev.Type.Class = event.MessageEventType
	if err := ev.Content.ParseRaw(ev.Type); err != nil {
		return
	}
	body := ev.Content.AsReaction()
	if body == nil {
		return
	}
	target := body.RelatesTo.GetAnnotationID().String()
	key := body.RelatesTo.GetAnnotationKey()
	if target == "" || key == "" {
		return
	}
	_ = c.db.AddReaction(storage.Reaction{
		RoomID:   ev.RoomID.String(),
		EventID:  ev.ID.String(),
		TargetID: target,
		Sender:   ev.Sender.String(),
		Key:      key,
	})
}

// EditSuffix marks a message whose text was replaced. The stored body stays the new text.
func EditSuffix(edited bool) string {
	if !edited {
		return ""
	}
	return " (edited)"
}

// ReactionSuffix is the count list appended to a message line.
func ReactionSuffix(counts []ReactionCount) string {
	if len(counts) == 0 {
		return ""
	}
	parts := make([]string, len(counts))
	for i, count := range counts {
		parts[i] = count.Key + " " + itoa(count.N)
	}
	return "  " + strings.Join(parts, "  ")
}

// ReactionCount is one emoji and how many people sent it.
type ReactionCount struct {
	Key string
	N   int
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits [20]byte
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return string(digits[i:])
}

// ToggleReaction sends an annotation, or redacts it when this account already sent that key.
func (c *Client) ToggleReaction(ctx context.Context, roomID, targetID, key string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return errors.New("empty reaction")
	}
	c.mu.Lock()
	mx := c.mx
	self := c.userID
	c.mu.Unlock()
	if mx == nil {
		return errors.New("not connected")
	}
	existing, err := c.db.OwnReaction(roomID, targetID, self, key)
	if err != nil {
		return err
	}
	if existing != "" {
		return c.Redact(ctx, roomID, existing, self)
	}
	content := &event.ReactionEventContent{}
	content.RelatesTo = *(&event.RelatesTo{}).SetAnnotation(id.EventID(targetID), key)
	resp, err := c.dispatchSend(ctx, mx, roomID, event.EventReaction, content)
	if err != nil {
		return err
	}
	eventID := resp.EventID.String()
	if eventID == "" {
		return nil
	}
	if err := c.db.AddReaction(storage.Reaction{
		RoomID:   roomID,
		EventID:  eventID,
		TargetID: targetID,
		Sender:   self,
		Key:      key,
	}); err != nil {
		return err
	}
	c.emit(UIEvent{Kind: EventSynced})
	return nil
}
