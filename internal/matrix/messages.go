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

	"gitlab.com/nurinet/nurimat/internal/storage"
)

// Outgoing classifies a composer line. A "/me " prefix sends m.emote without
// the prefix. A "/notice " prefix sends m.notice. Anything else is m.text.
func Outgoing(body string) (msgtype, text string) {
	switch {
	case strings.HasPrefix(body, "/me "):
		return "m.emote", strings.TrimPrefix(body, "/me ")
	case strings.HasPrefix(body, "/notice "):
		return "m.notice", strings.TrimPrefix(body, "/notice ")
	default:
		return "m.text", body
	}
}

// RenderLine formats one stored message for the chat buffer.
func RenderLine(senderLabel, body, msgtype string) string {
	switch msgtype {
	case "m.emote":
		return "* " + senderLabel + " " + body
	case "m.notice":
		return "[notice] " + senderLabel + ": " + body
	default:
		return senderLabel + ": " + body
	}
}

// Send posts one m.room.message and writes a local echo with the returned event id.
func (c *Client) Send(ctx context.Context, roomID, raw string) error {
	raw = strings.TrimRight(raw, "\r\n")
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	msgtype, body := Outgoing(raw)
	if strings.TrimSpace(body) == "" {
		return nil
	}
	c.mu.Lock()
	mx := c.mx
	user := c.userID
	c.mu.Unlock()
	if room, err := c.db.Room(roomID); err == nil && room.Successor != "" {
		return errors.New("this room was upgraded to " + room.Successor)
	}
	if mx == nil {
		return errors.New("not connected")
	}
	content := &event.MessageEventContent{
		MsgType: event.MessageType(msgtype),
		Body:    body,
	}
	resp, err := mx.SendMessageEvent(ctx, id.RoomID(roomID), event.EventMessage, content)
	if err != nil {
		return err
	}
	eventID := resp.EventID.String()
	if eventID == "" {
		eventID = "local"
	}
	err = c.db.UpsertMessage(storage.Message{
		RoomID:    roomID,
		EventID:   eventID,
		Sender:    user,
		Body:      body,
		MsgType:   msgtype,
		Timestamp: time.Now().UnixMilli(),
	})
	if err != nil {
		return err
	}
	c.emit(UIEvent{Kind: EventSynced})
	return nil
}

// Relation attaches an edit, a rich reply, or a thread to an outgoing message.
type Relation struct {
	EditOf     string
	ReplyTo    string
	ThreadRoot string
}

// SendRelation posts a message with an optional edit, reply, or thread relation.
func (c *Client) SendRelation(ctx context.Context, roomID, raw string, rel Relation) error {
	if rel.EditOf == "" && rel.ReplyTo == "" && rel.ThreadRoot == "" {
		return c.Send(ctx, roomID, raw)
	}
	raw = strings.TrimRight(raw, "\r\n")
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	msgtype, body := Outgoing(raw)
	if strings.TrimSpace(body) == "" {
		return nil
	}
	c.mu.Lock()
	mx := c.mx
	user := c.userID
	c.mu.Unlock()
	if room, err := c.db.Room(roomID); err == nil && room.Successor != "" {
		return errors.New("this room was upgraded to " + room.Successor)
	}
	if mx == nil {
		return errors.New("not connected")
	}
	content := &event.MessageEventContent{
		MsgType: event.MessageType(msgtype),
		Body:    body,
	}
	if rel.EditOf != "" {
		content.SetEdit(id.EventID(rel.EditOf))
	} else {
		if rel.ThreadRoot != "" {
			content.RelatesTo = (&event.RelatesTo{}).SetThread(id.EventID(rel.ThreadRoot), id.EventID(rel.ThreadRoot))
		}
		if rel.ReplyTo != "" {
			if content.RelatesTo == nil {
				content.RelatesTo = &event.RelatesTo{}
			}
			content.RelatesTo.SetReplyTo(id.EventID(rel.ReplyTo))
		}
	}
	resp, err := mx.SendMessageEvent(ctx, id.RoomID(roomID), event.EventMessage, content)
	if err != nil {
		return err
	}
	if rel.EditOf != "" {
		if err := c.db.SaveEdit(storage.Edit{
			RoomID:    roomID,
			TargetID:  rel.EditOf,
			Body:      body,
			Timestamp: time.Now().UnixMilli(),
		}); err != nil {
			return err
		}
		c.emit(UIEvent{Kind: EventSynced})
		return nil
	}
	eventID := resp.EventID.String()
	if eventID == "" {
		eventID = "local"
	}
	err = c.db.UpsertMessage(storage.Message{
		RoomID:     roomID,
		EventID:    eventID,
		Sender:     user,
		Body:       body,
		MsgType:    msgtype,
		Timestamp:  time.Now().UnixMilli(),
		ReplyTo:    rel.ReplyTo,
		ThreadRoot: rel.ThreadRoot,
	})
	if err != nil {
		return err
	}
	c.emit(UIEvent{Kind: EventSynced})
	return nil
}
