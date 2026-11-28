// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package app

import (
	"context"
	"errors"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/IMetZach/NuriMat/internal/command"
	"github.com/IMetZach/NuriMat/internal/matrix"
	"github.com/IMetZach/NuriMat/internal/storage"
	"github.com/IMetZach/NuriMat/internal/ui"
)

type typingPulse struct{}

func (m Model) visibleCommands() []command.Command {
	var out []command.Command
	for _, cmd := range m.registry.Filter(m.paletteIn.Value()) {
		if m.allow(cmd.ID) {
			out = append(out, cmd)
		}
	}
	return out
}

func (m Model) allow(id string) bool {
	connected := m.client.HasToken()
	self := m.client.UserID()
	switch id {
	case "login", "toggle-left", "toggle-right", "quit", "reload":
		return true
	case "join", "knock", "create", "direct", "presence-online", "presence-unavailable", "presence-offline":
		return connected
	case "leave", "forget", "history":
		return connected && m.activeID != ""
	case "invite":
		return connected && m.activeID != "" && matrix.CanInvite(m.power, self)
	case "kick":
		return connected && m.activeID != "" && matrix.UserLevel(m.power, self) >= m.power.Kick
	case "ban":
		return connected && m.activeID != "" && matrix.UserLevel(m.power, self) >= m.power.Ban
	case "redact":
		msg, ok := m.selectedMessage()
		return connected && ok && matrix.CanRedact(m.power, self, msg.Sender)
	case "reply", "react", "thread", "save-message":
		_, ok := m.selectedMessage()
		return connected && ok
	case "edit":
		msg, ok := m.selectedMessage()
		return connected && ok && msg.Sender == self
	case "download":
		msg, ok := m.selectedMessage()
		return connected && ok && msg.URL != ""
	case "upload":
		return connected && m.activeID != ""
	case "close-thread":
		return m.threadRoot != ""
	case "setup-recovery", "unlock-recovery":
		return m.client.HasCrypto()
	case "verify":
		return m.client.HasCrypto() && m.activeID != ""
	case "accept-verification":
		return m.client.HasVerificationRequest()
	case "sas-match", "sas-differ":
		return m.client.HasSAS()
	case "hide-recovery":
		return m.client.HasRecoveryKey()
	case "ignore":
		return connected && m.activeID != ""
	case "report":
		_, ok := m.selectedMessage()
		return connected && ok
	case "unignore":
		return connected && len(m.ignored) > 0
	case "favourite", "low-priority", "clear-tag", "search":
		return connected && m.activeID != ""
	case "url-grabber":
		room, ok := m.activeRoom()
		return connected && ok && !room.Space
	case "devices":
		return connected
	case "rename-device", "delete-device":
		return connected && m.deviceID != ""
	case "sso":
		return !connected && m.client.HasSSO()
	case "mutual":
		return connected && m.activeID != ""
	case "about":
		return true
	default:
		return true
	}
}

func (m Model) roomEncrypted() bool {
	room, ok := m.activeRoom()
	return ok && room.Encrypted
}

func (m Model) activeRoom() (storage.Room, bool) {
	for _, room := range m.rooms {
		if room.ID == m.activeID {
			return room, true
		}
	}
	return storage.Room{}, false
}

func (m Model) urlGrabbing() bool {
	room, ok := m.activeRoom()
	return ok && m.client.Grabbing(room)
}

func (m Model) switchRooms(query string) []storage.Room {
	return matrix.FilterRooms(matrix.SwitchableRooms(m.rooms), query)
}

func (m Model) recoverySetupCmd(password string) tea.Cmd {
	return func() tea.Msg {
		key, err := m.client.SetupRecovery(m.client.Context(), password)
		if key != "" {
			return matrix.UIEvent{Kind: matrix.EventSynced}
		}
		if err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventSynced}
	}
}

func (m Model) recoveryUnlockCmd(key string) tea.Cmd {
	return func() tea.Msg {
		if err := m.client.UnlockRecovery(m.client.Context(), key); err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventStatus, Text: "recovery unlocked"}
	}
}

func (m Model) verifyCmd(user string) tea.Cmd {
	return func() tea.Msg {
		if err := m.client.StartVerification(m.client.Context(), user); err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventStatus, Text: "verification requested"}
	}
}

func (m Model) acceptVerificationCmd() tea.Cmd {
	return func() tea.Msg {
		if err := m.client.AcceptVerification(m.client.Context()); err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventStatus, Text: "verification accepted"}
	}
}

func (m Model) confirmSASCmd() tea.Cmd {
	return func() tea.Msg {
		if err := m.client.ConfirmSAS(m.client.Context()); err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventSynced}
	}
}

func (m Model) rejectSASCmd() tea.Cmd {
	return func() tea.Msg {
		if err := m.client.RejectSAS(m.client.Context()); err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventStatus, Text: "verification cancelled"}
	}
}

func (m Model) visibleMessages() []storage.Message {
	var out []storage.Message
	self := m.client.UserID()
	for _, msg := range m.messages {
		if matrix.HideSender(msg.Sender, self, m.ignored) {
			continue
		}
		if m.threadRoot != "" {
			if matrix.InThread(msg, m.threadRoot) {
				out = append(out, msg)
			}
			continue
		}
		if matrix.OnMainTimeline(msg) {
			out = append(out, msg)
		}
	}
	return out
}

func (m Model) messageIndex() int {
	visible := m.visibleMessages()
	if len(visible) == 0 {
		return 0
	}
	for i, msg := range visible {
		if msg.EventID == m.selected {
			return i
		}
	}
	return len(visible) - 1
}

func (m Model) selectedMessage() (storage.Message, bool) {
	visible := m.visibleMessages()
	if len(visible) == 0 {
		return storage.Message{}, false
	}
	return visible[m.messageIndex()], true
}

func (m Model) moveMessage(delta int) Model {
	visible := m.visibleMessages()
	if len(visible) == 0 {
		return m
	}
	next := m.messageIndex() + delta
	if next < 0 {
		next = 0
	}
	if next >= len(visible) {
		next = len(visible) - 1
	}
	m.selected = visible[next].EventID
	return m
}

func (m Model) reactionCounts(eventID string) []matrix.ReactionCount {
	counts := map[string]int{}
	var order []string
	for _, reaction := range m.reactions {
		if reaction.TargetID != eventID {
			continue
		}
		if counts[reaction.Key] == 0 {
			order = append(order, reaction.Key)
		}
		counts[reaction.Key]++
	}
	out := make([]matrix.ReactionCount, len(order))
	for i, key := range order {
		out[i] = matrix.ReactionCount{Key: key, N: counts[key]}
	}
	return out
}

func (m Model) markRead() (Model, tea.Cmd) {
	if m.activeID != "" {
		_ = m.client.DB().ClearUnread(m.activeID)
		delete(m.unread, m.activeID)
	}
	if m.activeID == "" || len(m.messages) == 0 {
		return m, nil
	}
	last := m.messages[len(m.messages)-1]
	if last.EventID == "" || last.EventID == m.readSent {
		return m, nil
	}
	m.readSent = last.EventID
	room, eventID := m.activeID, last.EventID
	return m, func() tea.Msg {
		if err := m.client.SendReceipt(m.client.Context(), room, eventID); err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return nil
	}
}

func (m Model) armTyping() tea.Cmd {
	return tea.Tick(3*time.Second, func(time.Time) tea.Msg { return typingPulse{} })
}

func (m Model) typingCmd(room string, typing bool) tea.Cmd {
	if room == "" {
		return nil
	}
	return func() tea.Msg {
		_ = m.client.SetTyping(m.client.Context(), room, typing)
		return nil
	}
}

func (m Model) syncTyping(cmd tea.Cmd) (tea.Model, tea.Cmd) {
	want := m.activeID != "" && strings.TrimSpace(m.input.Value()) != ""
	if want == m.typingOn {
		return m, cmd
	}
	m.typingOn = want
	extra := m.typingCmd(m.activeID, want)
	if want {
		return m, tea.Batch(cmd, extra, m.armTyping())
	}
	return m, tea.Batch(cmd, extra)
}

func (m Model) typingText() string {
	if m.activeID == "" {
		return ""
	}
	names := map[string]string{}
	for _, mem := range m.members {
		names[mem.UserID] = mem.DisplayName
	}
	var typing []string
	self := m.client.UserID()
	for _, id := range m.client.TypingUsers(m.activeID) {
		if id == self {
			continue
		}
		typing = append(typing, matrix.SenderLabel(names[id], id))
	}
	return matrix.TypingLine(typing)
}

func (m Model) presenceStyle(presence string) lipgloss.Style {
	color := m.theme.Foreground
	switch presence {
	case "online":
		color = m.theme.RosterActive
	case "unavailable":
		color = m.theme.RosterAway
	case "offline":
		color = m.theme.RosterOffline
	}
	return lipgloss.NewStyle().Foreground(color).Background(m.theme.Background)
}

func (m Model) ask(kind promptKind, action, title string) (tea.Model, tea.Cmd) {
	m.action = action
	return m.openPrompt(kind, title)
}

func (m Model) runRoom(label string, fn func(context.Context, string) error) (tea.Model, tea.Cmd) {
	m.overlay = overlayNone
	if m.activeID == "" {
		m.status = "no room open"
		return m, nil
	}
	room := m.activeID
	m.status = label
	return m, func() tea.Msg {
		if err := fn(m.client.Context(), room); err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventStatus, Text: label}
	}
}

func (m Model) presenceCmd(presence string) tea.Cmd {
	return func() tea.Msg {
		if err := m.client.SetPresence(m.client.Context(), presence); err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventStatus, Text: presence}
	}
}

func (m Model) fetchHistory() (tea.Model, tea.Cmd) {
	m.overlay = overlayNone
	if m.activeID == "" {
		m.status = "no room open"
		return m, nil
	}
	room := m.activeID
	m.status = "loading history"
	return m, func() tea.Msg {
		if err := m.client.Backfill(m.client.Context(), room); err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventSynced}
	}
}

func (m Model) redactSelected() (tea.Model, tea.Cmd) {
	m.overlay = overlayNone
	msg, ok := m.selectedMessage()
	if !ok {
		m.status = "no message selected"
		return m, nil
	}
	room, eventID, sender := msg.RoomID, msg.EventID, msg.Sender
	if room == "" {
		room = m.activeID
	}
	m.status = "redacting"
	return m, func() tea.Msg {
		if err := m.client.Redact(m.client.Context(), room, eventID, sender); err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventSynced}
	}
}

func (m Model) submitAction(value string) (tea.Model, tea.Cmd) {
	action := m.action
	room := m.activeID
	m, cmd := m.closeOverlay()
	switch action {
	case "invite":
		m.status = "inviting"
		return m, tea.Batch(cmd, func() tea.Msg {
			if err := m.client.Invite(m.client.Context(), room, value); err != nil {
				return matrix.UIEvent{Kind: matrix.EventError, Err: err}
			}
			return matrix.UIEvent{Kind: matrix.EventStatus, Text: "invited"}
		})
	case "kick":
		m.status = "kicking"
		return m, tea.Batch(cmd, func() tea.Msg {
			if err := m.client.Kick(m.client.Context(), room, value); err != nil {
				return matrix.UIEvent{Kind: matrix.EventError, Err: err}
			}
			return matrix.UIEvent{Kind: matrix.EventStatus, Text: "kicked"}
		})
	case "ban":
		m.status = "banning"
		return m, tea.Batch(cmd, func() tea.Msg {
			if err := m.client.Ban(m.client.Context(), room, value); err != nil {
				return matrix.UIEvent{Kind: matrix.EventError, Err: err}
			}
			return matrix.UIEvent{Kind: matrix.EventStatus, Text: "banned"}
		})
	case "knock":
		m.status = "knocking"
		return m, tea.Batch(cmd, func() tea.Msg {
			if err := m.client.Knock(m.client.Context(), value); err != nil {
				return matrix.UIEvent{Kind: matrix.EventError, Err: err}
			}
			return matrix.UIEvent{Kind: matrix.EventStatus, Text: "knocked"}
		})
	case "search":
		m.status = "searching"
		return m, tea.Batch(cmd, m.searchCmd(room, value))
	case "report":
		msg, ok := m.selectedMessage()
		if !ok {
			return m, cmd
		}
		m.status = "reporting"
		return m, tea.Batch(cmd, m.reportCmd(room, msg.EventID, value))
	case "mutual":
		m.status = "looking up rooms"
		return m, tea.Batch(cmd, m.mutualCmd(value))
	case "rename-device":
		device := m.deviceID
		m.status = "renaming device"
		return m, tea.Batch(cmd, m.renameDeviceCmd(device, value, ""))
	case "create":
		m.status = "creating"
		return m, tea.Batch(cmd, func() tea.Msg {
			id, err := m.client.CreateRoom(m.client.Context(), value)
			if err != nil {
				return matrix.UIEvent{Kind: matrix.EventError, Err: err}
			}
			return joined{id: id}
		})
	case "direct":
		m.status = "opening"
		return m, tea.Batch(cmd, func() tea.Msg {
			id, err := m.client.CreateDirect(m.client.Context(), value)
			if err != nil {
				return matrix.UIEvent{Kind: matrix.EventError, Err: err}
			}
			return joined{id: id}
		})
	case "react":
		msg, ok := m.selectedMessage()
		if !ok {
			m.status = "no message selected"
			return m, cmd
		}
		room, target := m.activeID, msg.EventID
		m.status = "reacting"
		return m, tea.Batch(cmd, func() tea.Msg {
			if err := m.client.ToggleReaction(m.client.Context(), room, target, value); err != nil {
				return matrix.UIEvent{Kind: matrix.EventError, Err: err}
			}
			return matrix.UIEvent{Kind: matrix.EventSynced}
		})
	case "upload":
		room := m.activeID
		m.status = "uploading"
		return m, tea.Batch(cmd, func() tea.Msg {
			if err := m.client.UploadFile(m.client.Context(), room, value); err != nil {
				return matrix.UIEvent{Kind: matrix.EventError, Err: err}
			}
			return matrix.UIEvent{Kind: matrix.EventSynced}
		})
	default:
		return m, cmd
	}
}

func (m Model) startReply() (tea.Model, tea.Cmd) {
	msg, ok := m.selectedMessage()
	m.overlay = overlayNone
	if !ok {
		m.status = "no message selected"
		return m, nil
	}
	m.replyTo = msg.EventID
	m.editOf = ""
	m.input.Placeholder = "reply"
	return m.focusComposer()
}

func (m Model) startEdit() (tea.Model, tea.Cmd) {
	msg, ok := m.selectedMessage()
	m.overlay = overlayNone
	if !ok {
		m.status = "no message selected"
		return m, nil
	}
	m.editOf = msg.EventID
	m.replyTo = ""
	m.input.Placeholder = "edit"
	m.input.SetValue(msg.Body)
	return m.focusComposer()
}

func (m Model) openThread() (tea.Model, tea.Cmd) {
	msg, ok := m.selectedMessage()
	m.overlay = overlayNone
	if !ok {
		m.status = "no message selected"
		return m, nil
	}
	if msg.ThreadRoot != "" {
		m.threadRoot = msg.ThreadRoot
	} else {
		m.threadRoot = msg.EventID
	}
	return m, nil
}

func (m Model) downloadSelected() (tea.Model, tea.Cmd) {
	msg, ok := m.selectedMessage()
	m.overlay = overlayNone
	if !ok || msg.URL == "" {
		m.status = "that message has no file"
		return m, nil
	}
	room, eventID := m.activeID, msg.EventID
	m.status = "downloading"
	return m, func() tea.Msg {
		path, err := m.client.DownloadFile(m.client.Context(), room, eventID)
		if err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventStatus, Text: path}
	}
}

func (m Model) ignoreCmd(user string, add bool) tea.Cmd {
	return func() tea.Msg {
		var err error
		if add {
			err = m.client.Ignore(m.client.Context(), user)
		} else {
			err = m.client.Unignore(m.client.Context(), user)
		}
		if err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventSynced}
	}
}

func (m Model) openIgnored() (tea.Model, tea.Cmd) {
	var items, ids []string
	for id := range m.ignored {
		items = append(items, id)
		ids = append(ids, id)
	}
	return m.openPick(pickList{kind: "unignore", title: "Unignore", items: items, ids: ids}), nil
}

func (m Model) tagCmd(kind string) (tea.Model, tea.Cmd) {
	room := m.activeID
	m, cmd := m.closeOverlay()
	m.status = "updating tag"
	return m, tea.Batch(cmd, func() tea.Msg {
		var err error
		switch kind {
		case "favourite":
			err = m.client.SetFavourite(m.client.Context(), room)
		case "low":
			err = m.client.SetLowPriority(m.client.Context(), room)
		default:
			err = m.client.ClearTag(m.client.Context(), room)
		}
		if err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventSynced}
	})
}

func (m Model) searchCmd(room, term string) tea.Cmd {
	return func() tea.Msg {
		hits, err := m.client.Search(m.client.Context(), room, term)
		if err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		items := make([]string, len(hits))
		ids := make([]string, len(hits))
		for i, hit := range hits {
			items[i] = hit.Body
			if !hit.InTimeline {
				items[i] += " (not in the local timeline)"
			}
			ids[i] = hit.EventID
		}
		return pickList{kind: "search", title: "Search", items: items, ids: ids}
	}
}

func (m Model) devicesCmd() tea.Cmd {
	return func() tea.Msg {
		devices, err := m.client.Devices(m.client.Context())
		if err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		items := make([]string, len(devices))
		ids := make([]string, len(devices))
		for i, device := range devices {
			items[i] = device.Name + " " + device.ID
			if device.Current {
				items[i] += " this device"
			}
			ids[i] = device.ID
		}
		return pickList{kind: "device", title: "Devices", items: items, ids: ids}
	}
}

func (m Model) renameDeviceCmd(device, name, password string) tea.Cmd {
	return func() tea.Msg {
		err := m.client.RenameDevice(m.client.Context(), device, name, password)
		if errors.Is(err, matrix.ErrNeedAuth) {
			return needAuth{action: "rename-device", device: device, name: name}
		}
		if err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventStatus, Text: "device renamed"}
	}
}

func (m Model) deleteDeviceCmd(device, password string) tea.Cmd {
	return func() tea.Msg {
		err := m.client.DeleteDevice(m.client.Context(), device, password)
		if errors.Is(err, matrix.ErrNeedAuth) {
			return needAuth{action: "delete-device", device: device}
		}
		if err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventSynced}
	}
}

func (m Model) mutualCmd(user string) tea.Cmd {
	return func() tea.Msg {
		rooms, err := m.client.MutualRooms(m.client.Context(), user)
		if err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		items := make([]string, len(rooms))
		ids := make([]string, len(rooms))
		for i, room := range rooms {
			items[i] = matrix.DisplayLabel(room)
			ids[i] = room.ID
		}
		return pickList{kind: "mutual", title: "Mutual rooms", items: items, ids: ids}
	}
}

func (m Model) reportCmd(room, eventID, reason string) tea.Cmd {
	return func() tea.Msg {
		if err := m.client.Report(m.client.Context(), room, eventID, reason); err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventStatus, Text: "report sent"}
	}
}

func (m Model) ssoCheckCmd() tea.Cmd {
	hs, user := m.cfg.Account.Homeserver, m.cfg.Account.UserID
	return func() tea.Msg {
		_, _ = m.client.CheckSSO(m.client.Context(), hs, user)
		return nil
	}
}

func (m Model) ssoCmd() tea.Cmd {
	hs, user := m.cfg.Account.Homeserver, m.cfg.Account.UserID
	return func() tea.Msg {
		login, err := matrix.BeginSSO(m.client.Context(), hs)
		if err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return ssoStarted{login: login, user: user, hs: hs}
	}
}

func (m Model) waitSSO(msg ssoStarted) tea.Cmd {
	return func() tea.Msg {
		token, ok := <-msg.login.Token
		if msg.login.Cancel != nil {
			msg.login.Cancel()
		}
		if !ok || token == "" {
			return matrix.UIEvent{Kind: matrix.EventError, Err: errors.New("sso login was not finished")}
		}
		if err := m.client.FinishSSO(m.client.Context(), msg.hs, msg.user, token); err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventSynced}
	}
}

func (m Model) openEmoji() (tea.Model, tea.Cmd) {
	if _, ok := m.selectedMessage(); !ok {
		m.status = "no message selected"
		m.overlay = overlayNone
		return m, nil
	}
	images, _ := m.client.DB().ListPackImages()
	enabled, _ := m.client.DB().ListEmoteRooms()
	choices := matrix.EmojiChoices(images, m.activeID, enabled, "")
	labels := make([]string, len(choices))
	ids := make([]string, len(choices))
	for i, choice := range choices {
		labels[i] = choice.Label
		ids[i] = choice.Key
	}
	return m.openFind("react", "React", labels, ids)
}

func (m Model) openMembers(kind, title string) (tea.Model, tea.Cmd) {
	self := m.client.UserID()
	var labels, ids []string
	for _, mem := range m.members {
		if mem.UserID == "" || mem.UserID == self {
			continue
		}
		label := matrix.SenderLabel(mem.DisplayName, mem.UserID)
		if label != mem.UserID {
			label += "  " + mem.UserID
		}
		labels = append(labels, label)
		ids = append(ids, mem.UserID)
	}
	return m.openFind(kind, title, labels, ids)
}

func (m Model) openFind(kind, title string, labels, ids []string) (tea.Model, tea.Cmd) {
	m.overlay = overlayFind
	m.findKind = kind
	m.findTitle = title
	m.findAll = labels
	m.findAllIDs = ids
	m.findIn.SetValue("")
	m.picked = 0
	m.applyFind("")
	return m, m.findIn.Focus()
}

func (m *Model) applyFind(query string) {
	query = strings.TrimSpace(query)
	if query == "" {
		m.findItems = append([]string(nil), m.findAll...)
		m.findIDs = append([]string(nil), m.findAllIDs...)
		return
	}
	q := strings.ToLower(query)
	m.findItems = m.findItems[:0]
	m.findIDs = m.findIDs[:0]
	for i, label := range m.findAll {
		id := ""
		if i < len(m.findAllIDs) {
			id = m.findAllIDs[i]
		}
		if strings.Contains(strings.ToLower(label), q) || strings.Contains(strings.ToLower(id), q) {
			m.findItems = append(m.findItems, label)
			m.findIDs = append(m.findIDs, id)
		}
	}
}

func (m Model) findKey(name string, key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch name {
	case "up":
		m.picked = move(m.picked, -1, len(m.findItems))
		return m, nil
	case "down":
		m.picked = move(m.picked, 1, len(m.findItems))
		return m, nil
	case "enter":
		return m.chooseFind()
	}
	var cmd tea.Cmd
	m.findIn, cmd = m.findIn.Update(key)
	m.applyFind(m.findIn.Value())
	if m.picked >= len(m.findItems) {
		m.picked = 0
	}
	return m, cmd
}

func (m Model) chooseFind() (tea.Model, tea.Cmd) {
	if m.picked < 0 || m.picked >= len(m.findIDs) {
		return m, nil
	}
	id := m.findIDs[m.picked]
	switch m.findKind {
	case "react":
		m.action = "react"
		return m.submitAction(id)
	case "kick", "ban", "mutual":
		m.action = m.findKind
		return m.submitAction(id)
	case "ignore":
		m, cmd := m.closeOverlay()
		m.status = "ignoring"
		return m, tea.Batch(cmd, m.ignoreCmd(id, true))
	case "verify":
		m, cmd := m.closeOverlay()
		m.status = "starting verification"
		return m, tea.Batch(cmd, m.verifyCmd(id))
	default:
		return m.closeOverlay()
	}
}

func (m Model) openPick(list pickList) Model {
	m.overlay = overlayPick
	m.pickKind = list.kind
	m.pickTitle = list.title
	m.pickItems = list.items
	m.pickIDs = list.ids
	m.picked = 0
	return m
}

func (m Model) pickKey(name string) (tea.Model, tea.Cmd) {
	switch name {
	case "up":
		m.picked = move(m.picked, -1, len(m.pickItems))
		return m, nil
	case "down":
		m.picked = move(m.picked, 1, len(m.pickItems))
		return m, nil
	case "enter":
		return m.choosePick()
	default:
		return m, nil
	}
}

func (m Model) choosePick() (tea.Model, tea.Cmd) {
	if m.picked < 0 || m.picked >= len(m.pickIDs) {
		return m, nil
	}
	id := m.pickIDs[m.picked]
	kind := m.pickKind
	label := ""
	if m.picked < len(m.pickItems) {
		label = m.pickItems[m.picked]
	}
	m.overlay = overlayNone
	switch kind {
	case "unignore":
		m.status = "unignoring"
		return m, m.ignoreCmd(id, false)
	case "device":
		m.deviceID = id
		m.status = id
		return m, nil
	case "mutual":
		m.activeID = id
		m.reload()
		m.status = m.client.StatusLine()
		return m, nil
	case "search":
		if strings.Contains(label, "not in the local timeline") {
			m.status = "not in the local timeline"
			return m, nil
		}
		if !m.selectEvent(id) {
			m.status = "not in the local timeline"
			return m, nil
		}
		m.status = "selected"
		return m, nil
	default:
		return m, nil
	}
}

func (m *Model) selectEvent(id string) bool {
	visible := m.visibleMessages()
	for i, msg := range visible {
		if msg.EventID == id {
			m.msgIndex = i
			m.selected = id
			return true
		}
	}
	return false
}

func (m Model) pickBox() string {
	var b strings.Builder
	b.WriteString(m.pickTitle)
	b.WriteString("\n\n")
	if len(m.pickItems) == 0 {
		b.WriteString(m.styles.Dim.Render("nothing to show"))
	}
	limit := len(m.pickItems)
	if limit > 10 {
		limit = 10
	}
	start := 0
	if m.picked >= limit {
		start = m.picked - limit + 1
	}
	for i := start; i < len(m.pickItems) && i < start+limit; i++ {
		line := ui.Fit(m.pickItems[i], 46)
		if i == m.picked {
			line = m.styles.OverlayOn.Render(line)
		}
		if i > start || len(m.pickItems) > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(line)
	}
	b.WriteString("\n\nEnter selects · Esc closes")
	return m.styles.Overlay.Width(52).Render(b.String())
}
