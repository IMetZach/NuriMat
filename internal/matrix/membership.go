// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"errors"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"

	"github.com/IMetZach/NuriMat/internal/storage"
)

// Leave leaves a room and drops it locally.
func (c *Client) Leave(ctx context.Context, roomID string) error {
	mx, err := c.online()
	if err != nil {
		return err
	}
	if _, err := mx.LeaveRoom(ctx, id.RoomID(roomID)); err != nil {
		return err
	}
	_ = c.dropDirect(ctx, roomID)
	_ = c.db.DeleteRoom(roomID)
	c.emit(UIEvent{Kind: EventSynced})
	return nil
}

// Forget leaves a room, forgets it, and drops it locally.
func (c *Client) Forget(ctx context.Context, roomID string) error {
	mx, err := c.online()
	if err != nil {
		return err
	}
	_, _ = mx.LeaveRoom(ctx, id.RoomID(roomID))
	if _, err := mx.ForgetRoom(ctx, id.RoomID(roomID)); err != nil {
		return err
	}
	_ = c.dropDirect(ctx, roomID)
	_ = c.db.DeleteRoom(roomID)
	c.emit(UIEvent{Kind: EventSynced})
	return nil
}

// Invite invites a user to a room.
func (c *Client) Invite(ctx context.Context, roomID, userID string) error {
	mx, self, err := c.onlineUser()
	if err != nil {
		return err
	}
	if err := c.require(roomID, func(p storage.Power) bool { return CanInvite(p, self) }, "not allowed to invite"); err != nil {
		return err
	}
	_, err = mx.InviteUser(ctx, id.RoomID(roomID), &mautrix.ReqInviteUser{UserID: id.UserID(userID)})
	return err
}

// Kick removes a user from a room.
func (c *Client) Kick(ctx context.Context, roomID, userID string) error {
	mx, self, err := c.onlineUser()
	if err != nil {
		return err
	}
	if err := c.require(roomID, func(p storage.Power) bool { return CanKick(p, self, userID) }, "not allowed to kick"); err != nil {
		return err
	}
	_, err = mx.KickUser(ctx, id.RoomID(roomID), &mautrix.ReqKickUser{UserID: id.UserID(userID)})
	return err
}

// Ban bans a user from a room.
func (c *Client) Ban(ctx context.Context, roomID, userID string) error {
	mx, self, err := c.onlineUser()
	if err != nil {
		return err
	}
	if err := c.require(roomID, func(p storage.Power) bool { return CanBan(p, self, userID) }, "not allowed to ban"); err != nil {
		return err
	}
	_, err = mx.BanUser(ctx, id.RoomID(roomID), &mautrix.ReqBanUser{UserID: id.UserID(userID)})
	return err
}

// Knock asks to join a room.
func (c *Client) Knock(ctx context.Context, roomIDOrAlias string) error {
	mx, err := c.online()
	if err != nil {
		return err
	}
	_, err = mx.KnockRoom(ctx, roomIDOrAlias, nil)
	return err
}

// CreateRoom creates a room and returns its id.
func (c *Client) CreateRoom(ctx context.Context, name string) (string, error) {
	mx, err := c.online()
	if err != nil {
		return "", err
	}
	req := &mautrix.ReqCreateRoom{Preset: "private_chat"}
	if name != "" {
		req.Name = name
	}
	resp, err := mx.CreateRoom(ctx, req)
	if err != nil {
		return "", err
	}
	_ = c.db.EnsureRoom(resp.RoomID.String())
	if name != "" {
		_ = c.db.SetRoomName(resp.RoomID.String(), name)
	}
	c.emit(UIEvent{Kind: EventSynced})
	return resp.RoomID.String(), nil
}

// Redact redacts one event when this account is allowed to.
func (c *Client) Redact(ctx context.Context, roomID, eventID, sender string) error {
	c.mu.Lock()
	mx := c.mx
	self := c.userID
	c.mu.Unlock()
	if mx == nil {
		return errors.New("not connected")
	}
	power, err := c.db.Power(roomID)
	if err != nil {
		return err
	}
	if !CanRedact(power, self, sender) {
		return errors.New("not allowed to redact that message")
	}
	if _, err := mx.RedactEvent(ctx, id.RoomID(roomID), id.EventID(eventID)); err != nil {
		return err
	}
	if err := c.db.RedactMessage(roomID, eventID); err != nil {
		return err
	}
	_ = c.db.DeleteReaction(roomID, eventID)
	_ = c.db.ClearReactions(roomID, eventID)
	c.emit(UIEvent{Kind: EventSynced})
	return nil
}

func (c *Client) online() (*mautrix.Client, error) {
	mx, _, err := c.onlineUser()
	return mx, err
}

func (c *Client) onlineUser() (*mautrix.Client, string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.mx == nil {
		return nil, "", errors.New("not connected")
	}
	return c.mx, c.userID, nil
}

func (c *Client) require(roomID string, ok func(storage.Power) bool, deny string) error {
	power, err := c.db.Power(roomID)
	if err != nil {
		return err
	}
	if !ok(power) {
		return errors.New(deny)
	}
	return nil
}

func (c *Client) applyTombstone(ev *event.Event) {
	if err := ev.Content.ParseRaw(ev.Type); err != nil || ev.RoomID == "" {
		return
	}
	tomb := ev.Content.AsTombstone()
	if tomb == nil || tomb.ReplacementRoom == "" {
		return
	}
	next := tomb.ReplacementRoom.String()
	_ = c.db.SetSuccessor(ev.RoomID.String(), next)
	c.mu.Lock()
	mx := c.mx
	c.mu.Unlock()
	if mx == nil {
		c.emit(UIEvent{Kind: EventUpgraded, Text: next})
		return
	}
	go c.followSuccessor(next)
}

func (c *Client) followSuccessor(roomID string) {
	joined, err := c.Join(c.root, roomID)
	if err != nil {
		c.emit(UIEvent{Kind: EventError, Err: err})
		return
	}
	c.emit(UIEvent{Kind: EventUpgraded, Text: joined})
}
