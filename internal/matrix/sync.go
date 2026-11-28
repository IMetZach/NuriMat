// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"encoding/json"
	"strings"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"

	"github.com/IMetZach/NuriMat/internal/storage"
)

// tokenStore persists the sync token and filter id in SQLite.
type tokenStore struct {
	db *storage.DB
}

func (s tokenStore) SaveFilterID(ctx context.Context, userID id.UserID, filterID string) error {
	return s.db.SaveFilterID(filterID)
}

func (s tokenStore) LoadFilterID(ctx context.Context, userID id.UserID) (string, error) {
	return s.db.LoadFilterID()
}

func (s tokenStore) SaveNextBatch(ctx context.Context, userID id.UserID, nextBatchToken string) error {
	return s.db.SaveNextBatch(nextBatchToken)
}

func (s tokenStore) LoadNextBatch(ctx context.Context, userID id.UserID) (string, error) {
	return s.db.LoadNextBatch()
}

func timelineFilter() *mautrix.Filter {
	return &mautrix.Filter{
		EventFormat: mautrix.EventFormatClient,
		AccountData: &mautrix.FilterPart{Limit: 20},
		Room: &mautrix.RoomFilter{
			State: &mautrix.FilterPart{
				LazyLoadMembers: false,
			},
			Timeline: &mautrix.FilterPart{
				Limit: 30,
			},
		},
	}
}

// onSync applies one /sync payload. It runs before mautrix parses events, so
// content is parsed here. Returning true lets the default syncer continue.
func (c *Client) onSync(_ context.Context, resp *mautrix.RespSync, _ string) bool {
	if resp == nil {
		return true
	}
	c.mu.Lock()
	userID := c.userID
	c.mu.Unlock()
	for _, ev := range resp.Presence.Events {
		c.applyPresence(ev)
	}
	for _, ev := range resp.AccountData.Events {
		c.applyAccount(ev)
	}
	for roomID, room := range resp.Rooms.Join {
		if room == nil {
			continue
		}
		_ = c.db.EnsureRoom(roomID.String())
		if room.Timeline.PrevBatch != "" {
			_ = c.db.SetPrevBatchIfEmpty(roomID.String(), room.Timeline.PrevBatch)
		}
		if c.applyState(roomID, userID, room.State.Events) {
			continue
		}
		if c.applyTimeline(roomID, userID, room.Timeline.Events) {
			continue
		}
		if room.StateAfter != nil {
			c.applyState(roomID, userID, room.StateAfter.Events)
		}
		for _, ev := range room.AccountData.Events {
			if ev == nil {
				continue
			}
			ev.RoomID = roomID
			if ev.Type.Type == event.AccountDataRoomTags.Type {
				c.applyTags(ev)
			}
		}
		c.applyEphemeral(roomID, room.Ephemeral.Events)
	}
	for roomID := range resp.Rooms.Leave {
		_ = c.db.DeleteRoom(roomID.String())
	}
	joined := map[string]bool{}
	for roomID := range resp.Rooms.Join {
		joined[roomID.String()] = true
	}
	c.markDirectFromStore()
	_ = c.db.DeleteOrphanRooms(joined)
	c.warnCrossSigning(c.root)
	c.emit(UIEvent{Kind: EventSynced})
	return true
}

func (c *Client) applyAccount(ev *event.Event) {
	if ev == nil {
		return
	}
	switch ev.Type.Type {
	case event.AccountDataIgnoredUserList.Type:
		c.applyIgnored(ev)
		return
	case event.AccountDataImagePackRooms.Type, event.AccountDataUnstableImagePackRooms.Type:
		c.applyEmoteRooms(ev)
		return
	case accountDataUserEmotes:
		c.applyUserEmotes(ev)
		return
	}
	if ev.Type.Type != event.AccountDataDirectChats.Type {
		return
	}
	ev.Type.Class = event.AccountDataEventType
	if err := ev.Content.ParseRaw(ev.Type); err != nil {
		return
	}
	dc := ev.Content.AsDirectChats()
	if dc == nil {
		return
	}
	if raw, err := json.Marshal(*dc); err == nil {
		_ = c.db.SaveAccountData(event.AccountDataDirectChats.Type, raw)
	}
}

func (c *Client) markDirectFromStore() {
	raw, err := c.db.LoadAccountData(event.AccountDataDirectChats.Type)
	if err != nil || len(raw) == 0 {
		return
	}
	current := map[string][]string{}
	if err := json.Unmarshal(raw, &current); err != nil {
		return
	}
	var ids []string
	seen := map[string]bool{}
	for _, rooms := range current {
		for _, id := range rooms {
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			ids = append(ids, id)
		}
	}
	_ = c.db.SetDirectRooms(ids)
}

func (c *Client) applyState(roomID id.RoomID, userID string, events []*event.Event) bool {
	for _, ev := range events {
		if ev == nil {
			continue
		}
		ev.RoomID = roomID
		if c.applyOne(ev, userID, false, true) {
			return true
		}
	}
	return false
}

func (c *Client) applyTimeline(roomID id.RoomID, userID string, events []*event.Event) bool {
	for _, ev := range events {
		if ev == nil {
			continue
		}
		ev.RoomID = roomID
		if c.applyOne(ev, userID, false, true) {
			return true
		}
	}
	return false
}

// applyOne stores one event. It returns true when this account left or was banned
// during a live sync, which drops the room. Historical backfill passes live as false.
func (c *Client) applyOne(ev *event.Event, userID string, accountData, live bool) bool {
	switch {
	case ev.StateKey != nil:
		ev.Type.Class = event.StateEventType
	case accountData:
		ev.Type.Class = event.AccountDataEventType
	default:
		ev.Type.Class = event.MessageEventType
	}
	switch ev.Type.Type {
	case event.EventEncrypted.Type:
		c.storeEncrypted(ev, userID, live)
	case event.EventMessage.Type, event.EventSticker.Type:
		if err := ev.Content.ParseRaw(ev.Type); err != nil {
			return false
		}
		c.storeMessage(ev, userID, live)
	case event.EventReaction.Type:
		c.applyReaction(ev)
	case event.CallInvite.Type:
		c.storeCall(ev, userID, live)
	case event.CallCandidates.Type, event.CallAnswer.Type, event.CallReject.Type, event.CallSelectAnswer.Type, event.CallNegotiate.Type, event.CallHangup.Type:
		return false
	case event.EventRedaction.Type:
		c.applyRedaction(ev)
	case event.StateMember.Type:
		if err := ev.Content.ParseRaw(ev.Type); err != nil {
			return false
		}
		return c.storeMember(ev, userID, live)
	case event.StateRoomName.Type:
		if err := ev.Content.ParseRaw(ev.Type); err != nil {
			return false
		}
		if name := ev.Content.AsRoomName(); name != nil {
			_ = c.db.SetRoomName(ev.RoomID.String(), name.Name)
		}
	case event.StateCanonicalAlias.Type:
		if err := ev.Content.ParseRaw(ev.Type); err != nil {
			return false
		}
		if alias := ev.Content.AsCanonicalAlias(); alias != nil && alias.Alias != "" {
			_ = c.db.SetRoomAlias(ev.RoomID.String(), alias.Alias.String())
		}
	case event.StateCreate.Type:
		if err := ev.Content.ParseRaw(ev.Type); err != nil {
			return false
		}
		if created := ev.Content.AsCreate(); created != nil && created.Type == event.RoomTypeSpace {
			_ = c.db.SetSpace(ev.RoomID.String())
		}
	case event.StateSpaceChild.Type:
		c.applySpaceChild(ev)
	case event.StateSpaceParent.Type:
		c.applySpaceParent(ev)
	case event.StatePowerLevels.Type:
		c.applyPower(ev)
	case event.StateEncryption.Type:
		_ = c.db.SetEncrypted(ev.RoomID.String(), true)
	case event.StateImagePack.Type, event.StateUnstableImagePack.Type:
		c.applyImagePack(ev)
	case event.StateHistoryVisibility.Type:
		if err := ev.Content.ParseRaw(ev.Type); err != nil {
			return false
		}
		if vis := ev.Content.AsHistoryVisibility(); vis != nil && vis.HistoryVisibility != "" {
			_ = c.db.SetHistoryVisibility(ev.RoomID.String(), string(vis.HistoryVisibility))
		}
	case event.StateTombstone.Type:
		c.applyTombstone(ev)
	}
	return false
}

func (c *Client) applyEphemeral(roomID id.RoomID, events []*event.Event) {
	for _, ev := range events {
		if ev == nil {
			continue
		}
		ev.RoomID = roomID
		switch ev.Type.Type {
		case event.EphemeralEventTyping.Type:
			c.applyTyping(ev)
		case event.EphemeralEventReceipt.Type:
			c.applyReceipts(ev)
		}
	}
}

func (c *Client) applyRedaction(ev *event.Event) {
	if c.skipIgnored(ev.Sender.String(), c.UserID()) {
		return
	}
	target := ev.Redacts.String()
	if target == "" {
		ev.Type.Class = event.MessageEventType
		if err := ev.Content.ParseRaw(ev.Type); err == nil {
			if body := ev.Content.AsRedaction(); body != nil {
				target = body.Redacts.String()
			}
		}
	}
	if target != "" && ev.RoomID != "" {
		_ = c.db.RedactMessage(ev.RoomID.String(), target)
		_ = c.db.DeleteReaction(ev.RoomID.String(), target)
		_ = c.db.ClearReactions(ev.RoomID.String(), target)
	}
}

func (c *Client) applySpaceChild(ev *event.Event) {
	if ev.StateKey == nil || ev.RoomID == "" {
		return
	}
	if err := ev.Content.ParseRaw(ev.Type); err != nil {
		return
	}
	child := ev.Content.AsSpaceChild()
	if child == nil || len(child.Via) == 0 {
		_ = c.db.DeleteSpaceChild(ev.RoomID.String(), *ev.StateKey)
		return
	}
	_ = c.db.UpsertSpaceChild(ev.RoomID.String(), *ev.StateKey, child.Order, ev.Timestamp)
}

func (c *Client) applySpaceParent(ev *event.Event) {
	if ev.StateKey == nil || ev.RoomID == "" {
		return
	}
	if err := ev.Content.ParseRaw(ev.Type); err != nil {
		return
	}
	parent := ev.Content.AsSpaceParent()
	if parent == nil || len(parent.Via) == 0 {
		_ = c.db.DeleteSpaceChild(*ev.StateKey, ev.RoomID.String())
		return
	}
	_ = c.db.UpsertSpaceChild(*ev.StateKey, ev.RoomID.String(), "", ev.Timestamp)
}

func (c *Client) storeEncrypted(ev *event.Event, self string, live bool) {
	if ev.ID == "" || ev.RoomID == "" {
		return
	}
	c.mu.Lock()
	helper := c.crypto
	c.mu.Unlock()
	if helper != nil {
		if dec, err := helper.Decrypt(c.root, ev); err == nil && dec != nil {
			c.storeDecrypted(dec, self, live)
			return
		}
	}
	fresh := !c.db.HasMessage(ev.RoomID.String(), ev.ID.String())
	_ = c.db.UpsertMessage(storage.Message{
		RoomID:    ev.RoomID.String(),
		EventID:   ev.ID.String(),
		Sender:    ev.Sender.String(),
		Body:      "[encrypted]",
		MsgType:   "m.room.encrypted",
		Timestamp: eventTime(ev),
	})
	if fresh && !c.skipIgnored(ev.Sender.String(), self) {
		c.noteUnread(ev.RoomID.String(), ev.Sender.String(), self, false, live)
	}
}

func (c *Client) storeMessage(ev *event.Event, self string, live bool) {
	if ev.ID == "" || ev.RoomID == "" {
		return
	}
	msg := ev.Content.AsMessage()
	if msg == nil {
		return
	}
	ignored := c.skipIgnored(ev.Sender.String(), self)
	if msg.RelatesTo.GetReplaceID() != "" {
		if !ignored {
			c.storeEdit(ev, msg)
		}
		return
	}
	msgtype := string(msg.MsgType)
	if ev.Type.Type == event.EventSticker.Type {
		msgtype = "m.sticker"
	}
	switch msgtype {
	case "m.text", "m.emote", "m.notice", "m.image", "m.file", "m.audio", "m.video", "m.location", "m.sticker":
	default:
		return
	}
	body := event.TrimReplyFallbackText(msg.Body)
	formatted := ""
	if msg.Format == event.FormatHTML {
		formatted = strings.TrimSpace(event.TrimReplyFallbackHTML(msg.FormattedBody))
	}
	if body == "" {
		body = msgtype
	}
	replyTo := msg.RelatesTo.GetNonFallbackReplyTo().String()
	threadRoot := msg.RelatesTo.GetThreadParent().String()
	mention := MentionsUser(msg, self, body)
	fresh := !c.db.HasMessage(ev.RoomID.String(), ev.ID.String())
	_ = c.db.UpsertMessage(storage.Message{
		RoomID:     ev.RoomID.String(),
		EventID:    ev.ID.String(),
		Sender:     ev.Sender.String(),
		Body:       body,
		MsgType:    msgtype,
		Timestamp:  eventTime(ev),
		ReplyTo:    replyTo,
		ThreadRoot: threadRoot,
		Formatted:  formatted,
		URL:        string(msg.URL),
		Mention:    mention,
	})
	if fresh && !ignored {
		c.noteUnread(ev.RoomID.String(), ev.Sender.String(), self, mention, live)
	}
	if msgtype == "m.text" || msgtype == "m.emote" || msgtype == "m.notice" {
		c.grabURLs(ev.RoomID.String(), body)
	}
}

func (c *Client) storeMember(ev *event.Event, self string, live bool) bool {
	if ev.StateKey == nil || ev.RoomID == "" {
		return false
	}
	mem := ev.Content.AsMember()
	if mem == nil {
		return false
	}
	userID := *ev.StateKey
	if live && self != "" && userID == self && (mem.Membership == event.MembershipLeave || mem.Membership == event.MembershipBan) {
		_ = c.db.DeleteRoom(ev.RoomID.String())
		return true
	}
	_ = c.db.UpsertMember(storage.Member{
		RoomID:      ev.RoomID.String(),
		UserID:      userID,
		DisplayName: mem.Displayname,
		Membership:  string(mem.Membership),
	})
	if mem.Membership == event.MembershipJoin {
		_ = c.db.SetJoinedTS(ev.RoomID.String(), userID, eventTime(ev))
	}
	return false
}

func eventTime(ev *event.Event) int64 {
	if ev.Timestamp > 0 {
		return ev.Timestamp
	}
	return 0
}
