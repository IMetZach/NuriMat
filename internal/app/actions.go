// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package app

import (
	"context"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"gitlab.com/nurinet/nurimat/internal/command"
	"gitlab.com/nurinet/nurimat/internal/matrix"
	"gitlab.com/nurinet/nurimat/internal/storage"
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
	case "login", "toggle-left", "toggle-right", "quit":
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
	case "reply", "react", "thread":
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
	case "setup-recovery", "unlock-recovery", "verify":
		return m.client.HasCrypto()
	case "accept-verification":
		return m.client.HasVerificationRequest()
	case "sas-match", "sas-differ":
		return m.client.HasSAS()
	case "hide-recovery":
		return m.client.HasRecoveryKey()
	default:
		return true
	}
}

func (m Model) roomEncrypted() bool {
	for _, room := range m.rooms {
		if room.ID == m.activeID {
			return room.Encrypted
		}
	}
	return false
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
	for _, msg := range m.messages {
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
	return lipgloss.NewStyle().Foreground(color)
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
