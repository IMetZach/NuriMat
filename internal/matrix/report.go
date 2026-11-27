// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"errors"

	"maunium.net/go/mautrix/id"
)

// Report sends a content report for one event. The event stays in the timeline.
func (c *Client) Report(ctx context.Context, roomID, eventID, reason string) error {
	c.mu.Lock()
	mx := c.mx
	c.mu.Unlock()
	if mx == nil {
		return errors.New("not connected")
	}
	if roomID == "" || eventID == "" {
		return errors.New("message required")
	}
	return mx.ReportEvent(ctx, id.RoomID(roomID), id.EventID(eventID), reason)
}
