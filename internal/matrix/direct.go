// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"encoding/json"
	"errors"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
)

// AddDirectRoom adds a room to one user's m.direct list.
func AddDirectRoom(current map[string][]string, userID, roomID string) map[string][]string {
	if current == nil {
		current = map[string][]string{}
	}
	for _, existing := range current[userID] {
		if existing == roomID {
			return current
		}
	}
	current[userID] = append(current[userID], roomID)
	return current
}

// RemoveDirectRoom drops a room from every user's m.direct list.
func RemoveDirectRoom(current map[string][]string, roomID string) map[string][]string {
	if current == nil {
		return map[string][]string{}
	}
	for user, rooms := range current {
		kept := make([]string, 0, len(rooms))
		for _, id := range rooms {
			if id != roomID {
				kept = append(kept, id)
			}
		}
		if len(kept) == 0 {
			delete(current, user)
			continue
		}
		current[user] = kept
	}
	return current
}

// CreateDirect opens a direct chat and records it in m.direct.
func (c *Client) CreateDirect(ctx context.Context, userID string) (string, error) {
	c.mu.Lock()
	mx := c.mx
	c.mu.Unlock()
	if mx == nil {
		return "", errors.New("not connected")
	}
	resp, err := mx.CreateRoom(ctx, &mautrix.ReqCreateRoom{
		Invite:   []id.UserID{id.UserID(userID)},
		IsDirect: true,
		Preset:   "trusted_private_chat",
	})
	if err != nil {
		return "", err
	}
	roomID := resp.RoomID.String()
	if err := c.rememberDirect(ctx, userID, roomID); err != nil {
		return roomID, err
	}
	_ = c.db.EnsureRoom(roomID)
	c.emit(UIEvent{Kind: EventSynced})
	return roomID, nil
}

func (c *Client) rememberDirect(ctx context.Context, userID, roomID string) error {
	c.mu.Lock()
	mx := c.mx
	c.mu.Unlock()
	if mx == nil {
		return errors.New("not connected")
	}
	current, err := c.loadDirect(ctx)
	if err != nil {
		return err
	}
	current = AddDirectRoom(current, userID, roomID)
	if err := mx.SetAccountData(ctx, event.AccountDataDirectChats.Type, current); err != nil {
		return err
	}
	return c.storeDirect(current)
}

// dropDirect removes a room from m.direct. A left room must not be created again
// from that list on the next start.
func (c *Client) dropDirect(ctx context.Context, roomID string) error {
	current, err := c.loadDirect(ctx)
	if err != nil {
		return err
	}
	next := RemoveDirectRoom(current, roomID)
	c.mu.Lock()
	mx := c.mx
	c.mu.Unlock()
	if mx != nil {
		if err := mx.SetAccountData(ctx, event.AccountDataDirectChats.Type, next); err != nil {
			return err
		}
	}
	return c.storeDirect(next)
}

func (c *Client) loadDirect(ctx context.Context) (map[string][]string, error) {
	raw, err := c.db.LoadAccountData(event.AccountDataDirectChats.Type)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		c.mu.Lock()
		mx := c.mx
		c.mu.Unlock()
		if mx == nil {
			return nil, errors.New("not connected")
		}
		fetched := map[string][]string{}
		err := mx.GetAccountData(ctx, event.AccountDataDirectChats.Type, &fetched)
		if err != nil && !errors.Is(err, mautrix.MNotFound) {
			return nil, err
		}
		if err == nil {
			return fetched, nil
		}
	}
	current := map[string][]string{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &current); err != nil {
			return nil, err
		}
	}
	return current, nil
}

func (c *Client) storeDirect(current map[string][]string) error {
	encoded, err := json.Marshal(current)
	if err != nil {
		return err
	}
	if err := c.db.SaveAccountData(event.AccountDataDirectChats.Type, encoded); err != nil {
		return err
	}
	var ids []string
	seen := map[string]bool{}
	for _, rooms := range current {
		for _, id := range rooms {
			if seen[id] {
				continue
			}
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return c.db.SetDirectRooms(ids)
}
