// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"gitlab.com/nurinet/nurimat/internal/command"
	"gitlab.com/nurinet/nurimat/internal/config"
	"gitlab.com/nurinet/nurimat/internal/matrix"
	"gitlab.com/nurinet/nurimat/internal/storage"
	"gitlab.com/nurinet/nurimat/internal/ui"
)

type focus int

const (
	focusRooms focus = iota
	focusInput
)

type overlayKind int

const (
	overlayNone overlayKind = iota
	overlayHelp
	overlayPalette
	overlaySwitch
	overlayPrompt
	overlayPick
	overlayAbout
	overlayFind
)

type promptKind int

const (
	promptNone promptKind = iota
	promptServer
	promptUser
	promptPassword
	promptJoin
	promptTarget
	promptRoom
	promptName
	promptAccount
	promptRecovery
	promptVerify
	promptSearch
	promptDevice
	promptReport
	promptAuth
)

// Model is the phase 0 terminal UI.
type Model struct {
	cfg      config.Config
	theme    ui.Theme
	styles   ui.Styles
	registry *command.Registry
	client   *matrix.Client
	log      *slog.Logger

	width  int
	height int
	status string
	focus  focus

	rooms      []storage.Room
	lines      []matrix.Line
	folded     map[string]bool
	cursor     int
	activeID   string
	messages   []storage.Message
	members    []storage.Member
	receipts   []storage.Receipt
	power      storage.Power
	msgIndex   int
	typingOn   bool
	readSent   string
	successor  string
	selected   string
	action     string
	replyTo    string
	editOf     string
	threadRoot string
	unread     map[string]storage.Unread
	reactions  []storage.Reaction

	input textinput.Model

	overlay    overlayKind
	prompt     promptKind
	promptIn   textinput.Model
	paletteIn  textinput.Model
	switchIn   textinput.Model
	commands   []command.Command
	picked     int
	switchHit  []storage.Room
	ignored    map[string]bool
	pickTitle  string
	pickKind   string
	pickItems  []string
	pickIDs    []string
	deviceID   string
	pending    string
	ssoCancel  func()
	findIn     textinput.Model
	findKind   string
	findTitle  string
	findAll    []string
	findAllIDs []string
	findItems  []string
	findIDs    []string
}

type connectResult struct{ err error }
type askPassword struct{}

// New builds the model and registers the phase 0 palette.
func New(cfg config.Config, theme ui.Theme, client *matrix.Client, log *slog.Logger) Model {
	in := textinput.New()
	in.Placeholder = "message"
	in.CharLimit = 4000
	in.Width = 40
	in = styleComposer(in, theme)

	palette := textinput.New()
	palette.Placeholder = "Filter commands"
	palette.CharLimit = 200
	palette.Width = 40

	switcher := textinput.New()
	switcher.Placeholder = "Jump to a chat"
	switcher.CharLimit = 200
	switcher.Width = 40

	prompt := textinput.New()
	prompt.CharLimit = 1024
	prompt.Width = 48

	find := textinput.New()
	find.Placeholder = "Filter"
	find.CharLimit = 200
	find.Width = 40

	m := Model{
		cfg:       cfg,
		theme:     theme,
		styles:    ui.NewStyles(theme),
		registry:  command.NewRegistry(),
		client:    client,
		log:       log,
		status:    "not connected",
		focus:     focusRooms,
		input:     in,
		paletteIn: palette,
		switchIn:  switcher,
		promptIn:  prompt,
		findIn:    find,
	}
	m.registry.Register(command.Command{ID: "login", Title: "Log in", Description: "Homeserver, user id, and password", Category: "Account", Aliases: []string{"login"}})
	m.registry.Register(command.Command{ID: "join", Title: "Join room", Description: "Join a room id or alias", Category: "Rooms", Aliases: []string{"join"}})
	m.registry.Register(command.Command{ID: "toggle-left", Title: "Toggle left sidebar", Description: "Show or hide direct messages and group chats", Category: "View"})
	m.registry.Register(command.Command{ID: "toggle-right", Title: "Toggle right sidebar", Description: "Show or hide members", Category: "View"})
	m.registry.Register(command.Command{ID: "quit", Title: "Quit", Description: "Leave nurimat", Category: "App", Aliases: []string{"exit"}})
	m.registry.Register(command.Command{ID: "reload", Title: "Reload UI", Description: "Redraw the screen at the current terminal size", Category: "App"})
	m.registry.Register(command.Command{ID: "leave", Title: "Leave room", Description: "Leave the open room", Category: "Rooms"})
	m.registry.Register(command.Command{ID: "forget", Title: "Forget room", Description: "Leave and forget the open room", Category: "Rooms"})
	m.registry.Register(command.Command{ID: "invite", Title: "Invite", Description: "Invite a user to the open room", Category: "Rooms"})
	m.registry.Register(command.Command{ID: "kick", Title: "Kick", Description: "Remove a user from the open room", Category: "Rooms"})
	m.registry.Register(command.Command{ID: "ban", Title: "Ban", Description: "Ban a user from the open room", Category: "Rooms"})
	m.registry.Register(command.Command{ID: "knock", Title: "Knock", Description: "Ask to join a room", Category: "Rooms"})
	m.registry.Register(command.Command{ID: "create", Title: "Create room", Description: "Create a room", Category: "Rooms"})
	m.registry.Register(command.Command{ID: "direct", Title: "New direct message", Description: "Start a direct chat", Category: "Rooms"})
	m.registry.Register(command.Command{ID: "redact", Title: "Redact message", Description: "Redact the selected message", Category: "Messages"})
	m.registry.Register(command.Command{ID: "history", Title: "Fetch more history", Description: "Load earlier messages", Category: "Messages"})
	m.registry.Register(command.Command{ID: "presence-online", Title: "Online", Description: "Set presence to online", Category: "Presence"})
	m.registry.Register(command.Command{ID: "presence-unavailable", Title: "Unavailable", Description: "Set presence to unavailable", Category: "Presence"})
	m.registry.Register(command.Command{ID: "presence-offline", Title: "Offline", Description: "Set presence to offline", Category: "Presence"})
	m.registry.Register(command.Command{ID: "reply", Title: "Reply", Description: "Quote the selected message", Category: "Messages"})
	m.registry.Register(command.Command{ID: "edit", Title: "Edit", Description: "Replace the selected message", Category: "Messages"})
	m.registry.Register(command.Command{ID: "react", Title: "React", Description: "Toggle a reaction on the selected message", Category: "Messages"})
	m.registry.Register(command.Command{ID: "thread", Title: "Open thread", Description: "Show the thread on the selected message", Category: "Messages"})
	m.registry.Register(command.Command{ID: "close-thread", Title: "Close thread", Description: "Return to the room", Category: "Messages"})
	m.registry.Register(command.Command{ID: "upload", Title: "Upload file", Description: "Send a local file", Category: "Messages"})
	m.registry.Register(command.Command{ID: "download", Title: "Download file", Description: "Save the selected file into the cache", Category: "Messages"})
	m.registry.Register(command.Command{ID: "save-message", Title: "Save message", Description: "Write the selected message to a text file", Category: "Messages"})
	m.registry.Register(command.Command{ID: "setup-recovery", Title: "Set up recovery", Description: "Create cross-signing, secret storage, and key backup", Category: "Encryption"})
	m.registry.Register(command.Command{ID: "unlock-recovery", Title: "Unlock recovery", Description: "Enter a recovery key", Category: "Encryption"})
	m.registry.Register(command.Command{ID: "hide-recovery", Title: "Hide recovery key", Description: "Remove the recovery key from the status line", Category: "Encryption"})
	m.registry.Register(command.Command{ID: "verify", Title: "Verify user", Description: "Start an emoji SAS verification with a member", Category: "Encryption"})
	m.registry.Register(command.Command{ID: "accept-verification", Title: "Accept verification", Description: "Accept an incoming verification request", Category: "Encryption"})
	m.registry.Register(command.Command{ID: "sas-match", Title: "SAS matches", Description: "Confirm the emoji or decimals match", Category: "Encryption"})
	m.registry.Register(command.Command{ID: "sas-differ", Title: "SAS differs", Description: "Cancel because the emoji or decimals differ", Category: "Encryption"})
	m.registry.Register(command.Command{ID: "ignore", Title: "Ignore user", Description: "Hide messages from a member of the open room", Category: "Messages"})
	m.registry.Register(command.Command{ID: "unignore", Title: "Unignore", Description: "Show a person again", Category: "Messages"})
	m.registry.Register(command.Command{ID: "favourite", Title: "Favourite", Description: "Sort this room to the top of its band", Category: "Rooms"})
	m.registry.Register(command.Command{ID: "low-priority", Title: "Low priority", Description: "Sort this room to the bottom of its band", Category: "Rooms"})
	m.registry.Register(command.Command{ID: "clear-tag", Title: "Clear tag", Description: "Remove favourite and low priority", Category: "Rooms"})
	m.registry.Register(command.Command{ID: "search", Title: "Search", Description: "Search the open room", Category: "Messages"})
	m.registry.Register(command.Command{ID: "devices", Title: "Devices", Description: "List sessions on this account", Category: "Account"})
	m.registry.Register(command.Command{ID: "rename-device", Title: "Rename device", Description: "Rename the selected session", Category: "Account"})
	m.registry.Register(command.Command{ID: "delete-device", Title: "Delete device", Description: "Delete the selected session", Category: "Account"})
	m.registry.Register(command.Command{ID: "sso", Title: "Log in with SSO", Description: "Open the homeserver login page", Category: "Account"})
	m.registry.Register(command.Command{ID: "mutual", Title: "Mutual rooms", Description: "Rooms shared with a member of the open room", Category: "Rooms"})
	m.registry.Register(command.Command{ID: "report", Title: "Report message", Description: "Report the selected message", Category: "Messages"})
	m.registry.Register(command.Command{ID: "about", Title: "About", Description: "Name, version, source, and license", Category: "App"})
	m.registry.Register(command.Command{ID: "url-grabber", Title: "Toggle URL grabber", Description: "Save links from this chat", Category: "Rooms"})
	m.reload()
	return m
}

// Init resumes a stored session or asks for a password.
func (m Model) Init() tea.Cmd {
	if m.client.HasToken() {
		return tea.Batch(m.waitEvents(), m.resumeCmd())
	}
	cmds := []tea.Cmd{m.waitEvents()}
	if m.cfg.Account.Homeserver != "" {
		cmds = append(cmds, m.ssoCheckCmd())
	}
	if m.cfg.Account.Homeserver != "" && m.cfg.Account.UserID != "" {
		cmds = append(cmds, func() tea.Msg { return askPassword{} })
	}
	return tea.Batch(cmds...)
}

func (m Model) waitEvents() tea.Cmd {
	ch := m.client.Events()
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return nil
		}
		return ev
	}
}

func (m Model) resumeCmd() tea.Cmd {
	hs, user := m.cfg.Account.Homeserver, m.cfg.Account.UserID
	return func() tea.Msg {
		return connectResult{err: m.client.Resume(m.client.Context(), hs, user)}
	}
}

func (m Model) loginCmd(password string) tea.Cmd {
	hs, user := m.cfg.Account.Homeserver, m.cfg.Account.UserID
	return func() tea.Msg {
		return connectResult{err: m.client.Login(m.client.Context(), hs, user, password)}
	}
}

func (m Model) joinCmd(room string) tea.Cmd {
	return func() tea.Msg {
		id, err := m.client.Join(m.client.Context(), room)
		if err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return joined{id: id}
	}
}

type joined struct{ id string }

type pickList struct {
	kind  string
	title string
	items []string
	ids   []string
}

type ssoStarted struct {
	login *matrix.SSOLogin
	user  string
	hs    string
}

type needAuth struct {
	action string
	device string
	name   string
}

func (m Model) sendCmd(body string, rel matrix.Relation) tea.Cmd {
	room := m.activeID
	return func() tea.Msg {
		if err := m.client.SendRelation(m.client.Context(), room, body, rel); err != nil {
			return matrix.UIEvent{Kind: matrix.EventError, Err: err}
		}
		return matrix.UIEvent{Kind: matrix.EventSynced}
	}
}

// Update handles keys, sync, and login results.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyMsg:
		return m.onKey(strings.ToLower(msg.String()), msg)
	case matrix.UIEvent:
		m = m.onMatrix(msg)
		cmds := []tea.Cmd{m.waitEvents()}
		if msg.Kind == matrix.EventError && errors.Is(msg.Err, matrix.ErrNeedLogin) {
			next, cmd := m.beginLogin()
			return next, tea.Batch(cmd, m.waitEvents())
		}
		m, read := m.markRead()
		if read != nil {
			cmds = append(cmds, read)
		}
		return m, tea.Batch(cmds...)
	case typingPulse:
		if !m.typingOn || m.focus != focusInput || m.activeID == "" {
			return m, nil
		}
		room := m.activeID
		return m, tea.Batch(func() tea.Msg {
			_ = m.client.SetTyping(m.client.Context(), room, true)
			return nil
		}, m.armTyping())
	case connectResult:
		return m.onConnect(msg)
	case askPassword:
		return m.beginLogin()
	case joined:
		m.activeID = msg.id
		m.reload()
		m.status = m.client.StatusLine()
		return m.focusComposer()
	case pickList:
		return m.openPick(msg), nil
	case ssoStarted:
		m.ssoCancel = msg.login.Cancel
		if msg.login.Opened {
			m.status = "waiting for SSO"
		} else {
			m.status = msg.login.URL
		}
		return m, m.waitSSO(msg)
	case needAuth:
		m.pending = msg.name
		m.deviceID = msg.device
		m.action = msg.action
		return m.openPrompt(promptAuth, "Account password")
	default:
		if name, ok := chordFromCSIString(fmt.Sprint(msg)); ok {
			return m.onKey(name, tea.KeyMsg{})
		}
	}
	return m, nil
}

func (m Model) onConnect(msg connectResult) (tea.Model, tea.Cmd) {
	if msg.err == nil {
		m.status = m.client.StatusLine()
		m.reload()
		return m, nil
	}
	if errors.Is(msg.err, matrix.ErrNeedLogin) {
		m.status = "not connected"
		return m.beginLogin()
	}
	m.status = msg.err.Error()
	return m, nil
}

func (m Model) onMatrix(ev matrix.UIEvent) Model {
	switch ev.Kind {
	case matrix.EventError:
		if ev.Err != nil {
			if ev.Err == matrix.ErrNeedLogin {
				m.status = "not connected"
				return m
			}
			m.status = ev.Err.Error()
		}
	case matrix.EventStatus:
		if ev.Text != "" {
			m.status = ev.Text
		}
	case matrix.EventUpgraded:
		if ev.Text != "" {
			m.activeID = ev.Text
			m.focus = focusRooms
			m.selected = ""
			m.status = "room upgraded"
		}
	default:
		if line := m.client.StatusLine(); line != "not connected" {
			m.status = line
		}
	}
	m.reload()
	return m
}

func (m Model) onKey(name string, key tea.KeyMsg) (tea.Model, tea.Cmd) {
	if name == "ctrl+c" {
		return m, tea.Quit
	}
	if matchKey(name, m.cfg.Keybindings.PrevMessage) {
		return m.moveMessage(-1), nil
	}
	if matchKey(name, m.cfg.Keybindings.NextMessage) {
		return m.moveMessage(1), nil
	}
	if matchKey(name, m.cfg.Keybindings.ToggleRoomList) {
		return m.toggleLeft(), nil
	}
	if matchKey(name, m.cfg.Keybindings.ToggleMembers) {
		return m.toggleRight(), nil
	}
	if m.overlay != overlayNone {
		return m.overlayKey(name, key)
	}
	if matchKey(name, m.cfg.Keybindings.CommandPalette) {
		return m.openPalette()
	}
	if m.isSwitcher(name) {
		return m.openSwitcher()
	}
	if matchKey(name, m.cfg.Keybindings.NextRoom) {
		return m.nextRoom()
	}
	if matchKey(name, m.cfg.Keybindings.Reply) {
		return m.startReply()
	}
	if matchKey(name, m.cfg.Keybindings.Edit) {
		return m.startEdit()
	}
	if matchKey(name, m.cfg.Keybindings.React) {
		return m.openEmoji()
	}
	if matchKey(name, m.cfg.Keybindings.Redact) {
		return m.redactSelected()
	}
	if id, ok := m.boundCommand(name); ok && m.allow(id) {
		return m.runCommand(id)
	}
	if m.focus == focusInput {
		return m.composerKey(name, key)
	}
	switch name {
	case "q":
		return m, tea.Quit
	case "?", "shift+/":
		return m.openHelp(), nil
	case "j", "down":
		m.cursor = move(m.cursor, 1, len(m.flat()))
		return m, nil
	case "k", "up":
		m.cursor = move(m.cursor, -1, len(m.flat()))
		return m, nil
	case " ", "space":
		return m.toggleFold(), nil
	case "[":
		return m.moveMessage(-1), nil
	case "]":
		return m.moveMessage(1), nil
	case "enter", "i":
		return m.openCursor(true)
	case "tab":
		return m.focusComposer()
	}
	return m, nil
}

func (m Model) composerKey(name string, key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch name {
	case "enter":
		body := m.input.Value()
		m.input.SetValue("")
		room := m.activeID
		rel := matrix.Relation{ReplyTo: m.replyTo, EditOf: m.editOf, ThreadRoot: m.threadRoot}
		m.replyTo = ""
		m.editOf = ""
		m.input.Placeholder = "message"
		m.typingOn = false
		stop := m.typingCmd(room, false)
		if room == "" || strings.TrimSpace(body) == "" {
			return m, stop
		}
		return m, tea.Batch(m.sendCmd(body, rel), stop)
	case "esc", "tab":
		room := m.activeID
		m.typingOn = false
		m.input.Blur()
		m.focus = focusRooms
		return m, m.typingCmd(room, false)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(key)
	return m.syncTyping(cmd)
}

func (m Model) overlayKey(name string, key tea.KeyMsg) (tea.Model, tea.Cmd) {
	if name == "esc" || (m.overlay == overlayPalette && matchKey(name, m.cfg.Keybindings.CommandPalette)) || (m.overlay == overlaySwitch && m.isSwitcher(name)) || (m.overlay == overlayHelp && (name == "?" || name == "shift+/")) {
		return m.closeOverlay()
	}
	switch m.overlay {
	case overlayHelp:
		return m, nil
	case overlayPalette:
		return m.paletteKey(name, key)
	case overlaySwitch:
		return m.switchKey(name, key)
	case overlayPrompt:
		return m.promptKey(name, key)
	case overlayPick:
		return m.pickKey(name)
	case overlayFind:
		return m.findKey(name, key)
	case overlayAbout:
		return m, nil
	default:
		return m, nil
	}
}

func (m Model) paletteKey(name string, key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch name {
	case "up":
		m.picked = move(m.picked, -1, len(m.commands))
		return m, nil
	case "down":
		m.picked = move(m.picked, 1, len(m.commands))
		return m, nil
	case "enter":
		if m.picked < 0 || m.picked >= len(m.commands) {
			return m, nil
		}
		return m.runCommand(m.commands[m.picked].ID)
	}
	var cmd tea.Cmd
	m.paletteIn, cmd = m.paletteIn.Update(key)
	m.commands = m.visibleCommands()
	if m.picked >= len(m.commands) {
		m.picked = 0
	}
	return m, cmd
}

func (m Model) switchKey(name string, key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch name {
	case "up":
		m.picked = move(m.picked, -1, len(m.switchHit))
		return m, nil
	case "down":
		m.picked = move(m.picked, 1, len(m.switchHit))
		return m, nil
	case "enter":
		if m.picked < 0 || m.picked >= len(m.switchHit) {
			return m, nil
		}
		m.activeID = m.switchHit[m.picked].ID
		m.reload()
		m, cmd := m.closeOverlay()
		m, read := m.markRead()
		focused, focusCmd := m.focusComposer()
		return focused, tea.Batch(cmd, focusCmd, read)
	}
	var cmd tea.Cmd
	m.switchIn, cmd = m.switchIn.Update(key)
	m.switchHit = m.switchRooms(m.switchIn.Value())
	if m.picked >= len(m.switchHit) {
		m.picked = 0
	}
	return m, cmd
}

func (m Model) promptKey(name string, key tea.KeyMsg) (tea.Model, tea.Cmd) {
	if name == "enter" {
		value := strings.TrimSpace(m.promptIn.Value())
		m.promptIn.SetValue("")
		return m.submitPrompt(value)
	}
	var cmd tea.Cmd
	m.promptIn, cmd = m.promptIn.Update(key)
	return m, cmd
}

func (m Model) submitPrompt(value string) (tea.Model, tea.Cmd) {
	if value == "" {
		return m, nil
	}
	switch m.prompt {
	case promptServer:
		m.cfg.Account.Homeserver = value
		if err := m.cfg.Save(); err != nil {
			m.status = err.Error()
		}
		return m.beginLogin()
	case promptUser:
		m.cfg.Account.UserID = value
		if err := m.cfg.Save(); err != nil {
			m.status = err.Error()
		}
		return m.beginLogin()
	case promptPassword:
		m, cmd := m.closeOverlay()
		m.status = "logging in"
		return m, tea.Batch(cmd, m.loginCmd(value))
	case promptAccount:
		m, cmd := m.closeOverlay()
		m.status = "setting up recovery"
		return m, tea.Batch(cmd, m.recoverySetupCmd(value))
	case promptRecovery:
		m, cmd := m.closeOverlay()
		m.status = "unlocking recovery"
		return m, tea.Batch(cmd, m.recoveryUnlockCmd(value))
	case promptVerify:
		m, cmd := m.closeOverlay()
		m.status = "starting verification"
		return m, tea.Batch(cmd, m.verifyCmd(value))
	case promptAuth:
		action := m.action
		name := m.pending
		device := m.deviceID
		m, cmd := m.closeOverlay()
		m.deviceID = device
		switch action {
		case "delete-device":
			m.status = "deleting device"
			return m, tea.Batch(cmd, m.deleteDeviceCmd(device, value))
		case "rename-device":
			m.status = "renaming device"
			return m, tea.Batch(cmd, m.renameDeviceCmd(device, name, value))
		default:
			return m, cmd
		}
	case promptJoin:
		m, cmd := m.closeOverlay()
		m.status = "joining"
		return m, tea.Batch(cmd, m.joinCmd(value))
	case promptTarget, promptRoom, promptName:
		return m.submitAction(value)
	default:
		return m.closeOverlay()
	}
}

func (m Model) runCommand(id string) (tea.Model, tea.Cmd) {
	switch id {
	case "login":
		return m.beginLogin()
	case "join":
		if !m.client.HasToken() {
			m.overlay = overlayNone
			m.status = "not connected"
			return m, nil
		}
		return m.openPrompt(promptJoin, "Room ID or alias")
	case "leave":
		return m.runRoom("left", func(ctx context.Context, room string) error { return m.client.Leave(ctx, room) })
	case "forget":
		return m.runRoom("forgot", func(ctx context.Context, room string) error { return m.client.Forget(ctx, room) })
	case "invite":
		return m.ask(promptTarget, "invite", "User ID")
	case "kick":
		return m.openMembers("kick", "Kick")
	case "ban":
		return m.openMembers("ban", "Ban")
	case "knock":
		return m.ask(promptRoom, "knock", "Room ID or alias")
	case "create":
		return m.ask(promptName, "create", "Room name")
	case "direct":
		return m.ask(promptTarget, "direct", "User ID")
	case "redact":
		return m.redactSelected()
	case "history":
		return m.fetchHistory()
	case "reply":
		return m.startReply()
	case "edit":
		return m.startEdit()
	case "react":
		return m.openEmoji()
	case "thread":
		return m.openThread()
	case "close-thread":
		m.threadRoot = ""
		m.overlay = overlayNone
		return m, nil
	case "upload":
		return m.ask(promptName, "upload", "File path")
	case "download":
		return m.downloadSelected()
	case "setup-recovery":
		return m.openPrompt(promptAccount, "Account password")
	case "unlock-recovery":
		return m.openPrompt(promptRecovery, "Recovery key")
	case "verify":
		return m.openMembers("verify", "Verify")
	case "accept-verification":
		m, cmd := m.closeOverlay()
		return m, tea.Batch(cmd, m.acceptVerificationCmd())
	case "sas-match":
		m, cmd := m.closeOverlay()
		return m, tea.Batch(cmd, m.confirmSASCmd())
	case "sas-differ":
		m, cmd := m.closeOverlay()
		return m, tea.Batch(cmd, m.rejectSASCmd())
	case "hide-recovery":
		m.client.HideRecoveryKey()
		m.overlay = overlayNone
		m.status = m.client.StatusLine()
		return m, nil
	case "ignore":
		return m.openMembers("ignore", "Ignore")
	case "unignore":
		return m.openIgnored()
	case "favourite":
		return m.tagCmd("favourite")
	case "low-priority":
		return m.tagCmd("low")
	case "clear-tag":
		return m.tagCmd("clear")
	case "search":
		return m.ask(promptName, "search", "Search")
	case "devices":
		m, cmd := m.closeOverlay()
		m.status = "loading devices"
		return m, tea.Batch(cmd, m.devicesCmd())
	case "rename-device":
		m.pending = ""
		return m.ask(promptName, "rename-device", "Device name")
	case "delete-device":
		return m.ask(promptAuth, "delete-device", "Account password")
	case "sso":
		m, cmd := m.closeOverlay()
		m.status = "opening SSO"
		return m, tea.Batch(cmd, m.ssoCmd())
	case "mutual":
		return m.openMembers("mutual", "Mutual rooms")
	case "about":
		m.overlay = overlayAbout
		return m, nil
	case "save-message":
		msg, ok := m.selectedMessage()
		m.overlay = overlayNone
		if !ok {
			m.status = "no message selected"
			return m, nil
		}
		path, err := m.client.SaveMessage(msg)
		if err != nil {
			m.status = err.Error()
			return m, nil
		}
		m.status = "saved " + path
		return m, nil
	case "url-grabber":
		room, ok := m.activeRoom()
		m.overlay = overlayNone
		if !ok || room.Space {
			m.status = "a space is not a chat"
			return m, nil
		}
		if _, err := m.client.ToggleURLGrab(room); err != nil {
			m.status = err.Error()
			return m, nil
		}
		m.status = m.client.StatusLine()
		return m, nil
	case "report":
		return m.ask(promptName, "report", "Reason")
	case "presence-online", "presence-unavailable", "presence-offline":
		presence := strings.TrimPrefix(id, "presence-")
		m.overlay = overlayNone
		m.status = presence
		return m, m.presenceCmd(presence)
	case "toggle-left":
		m.overlay = overlayNone
		return m.toggleLeft(), nil
	case "toggle-right":
		m.overlay = overlayNone
		return m.toggleRight(), nil
	case "quit":
		return m, tea.Quit
	case "reload":
		m.overlay = overlayNone
		m.status = "reloaded"
		return m, tea.Sequence(func() tea.Msg { return tea.ClearScreen() }, tea.WindowSize())
	default:
		return m, nil
	}
}

func (m Model) beginLogin() (tea.Model, tea.Cmd) {
	if strings.TrimSpace(m.cfg.Account.Homeserver) == "" {
		return m.openPrompt(promptServer, "Homeserver")
	}
	if strings.TrimSpace(m.cfg.Account.UserID) == "" {
		return m.openPrompt(promptUser, "User ID (@user:server)")
	}
	return m.openPrompt(promptPassword, "Password")
}

func (m Model) openPrompt(kind promptKind, title string) (tea.Model, tea.Cmd) {
	m.overlay = overlayPrompt
	m.prompt = kind
	m.promptIn.Placeholder = title
	m.promptIn.SetValue("")
	m.promptIn.EchoMode = textinput.EchoNormal
	if kind == promptPassword || kind == promptAccount || kind == promptAuth {
		m.promptIn.EchoMode = textinput.EchoPassword
	}
	return m, m.promptIn.Focus()
}

func (m Model) openPalette() (tea.Model, tea.Cmd) {
	m.overlay = overlayPalette
	m.picked = 0
	m.paletteIn.SetValue("")
	m.commands = m.visibleCommands()
	return m, m.paletteIn.Focus()
}

func (m Model) openSwitcher() (tea.Model, tea.Cmd) {
	m.overlay = overlaySwitch
	m.picked = 0
	m.switchIn.SetValue("")
	m.switchHit = m.switchRooms("")
	return m, m.switchIn.Focus()
}

func (m Model) openHelp() Model {
	m.overlay = overlayHelp
	return m
}

func (m Model) closeOverlay() (Model, tea.Cmd) {
	m.overlay = overlayNone
	m.prompt = promptNone
	m.paletteIn.Blur()
	m.switchIn.Blur()
	m.promptIn.Blur()
	m.findIn.Blur()
	m.action = ""
	m.promptIn.EchoMode = textinput.EchoNormal
	m.promptIn.SetValue("")
	return m, nil
}

func (m Model) focusComposer() (Model, tea.Cmd) {
	m.focus = focusInput
	return m, m.input.Focus()
}

func (m Model) toggleLeft() Model {
	m.cfg.UI.ShowRoomList = !m.cfg.UI.ShowRoomList
	if err := m.cfg.Save(); err != nil {
		m.status = err.Error()
	}
	return m
}

func (m Model) toggleRight() Model {
	m.cfg.UI.ShowMembers = !m.cfg.UI.ShowMembers
	if err := m.cfg.Save(); err != nil {
		m.status = err.Error()
	}
	return m
}

func (m Model) toggleFold() Model {
	line, ok := m.cursorLine()
	if !ok || !line.CanFold {
		return m
	}
	if m.folded == nil {
		m.folded = map[string]bool{}
	}
	if m.folded[line.RoomID] {
		delete(m.folded, line.RoomID)
	} else {
		m.folded[line.RoomID] = true
	}
	edges, err := m.client.SpaceChildren()
	if err != nil {
		m.status = err.Error()
		return m
	}
	m.lines = matrix.BuildSidebar(m.rooms, edges).Lines(m.folded)
	return m
}

func (m Model) cursorLine() (matrix.Line, bool) {
	n := 0
	for _, line := range m.lines {
		if !line.Selectable() {
			continue
		}
		if n == m.cursor {
			return line, true
		}
		n++
	}
	return matrix.Line{}, false
}

func (m Model) nextRoom() (Model, tea.Cmd) {
	flat := m.flat()
	if len(flat) == 0 {
		return m, nil
	}
	m.cursor = (m.cursor + 1) % len(flat)
	return m.openCursor(false)
}

func (m Model) openCursor(composer bool) (Model, tea.Cmd) {
	flat := m.flat()
	if m.cursor < 0 || m.cursor >= len(flat) {
		return m, nil
	}
	m.activeID = flat[m.cursor].ID
	m.reload()
	m, read := m.markRead()
	if composer {
		focused, cmd := m.focusComposer()
		return focused, tea.Batch(cmd, read)
	}
	return m, read
}

func (m *Model) reload() {
	rooms, err := m.client.Rooms()
	if err != nil {
		m.status = err.Error()
		return
	}
	if tags, err := m.client.DB().ListRoomTags(); err == nil {
		rooms = matrix.WithRoomTags(rooms, tags)
	}
	if members, err := m.client.DB().ListMembers(); err == nil {
		rooms = matrix.WithDMNames(rooms, m.client.UserID(), members)
	}
	m.ignored = map[string]bool{}
	if ids, err := m.client.DB().ListIgnored(); err == nil {
		for _, id := range ids {
			m.ignored[id] = true
		}
	}
	m.rooms = rooms
	edges, err := m.client.SpaceChildren()
	if err != nil {
		m.status = err.Error()
		return
	}
	m.lines = matrix.BuildSidebar(rooms, edges).Lines(m.folded)
	flat := m.flat()
	prev := m.activeID
	found := -1
	for i, room := range flat {
		if room.ID == m.activeID {
			found = i
			break
		}
	}
	if found < 0 && len(flat) > 0 {
		found = 0
		m.activeID = flat[0].ID
	}
	if found < 0 {
		m.activeID = ""
		m.cursor = 0
		m.loadActive(prev)
		return
	}
	m.cursor = found
	m.loadActive(prev)
}

func (m *Model) loadActive(prev string) {
	m.unread, _ = m.client.DB().ListUnread()
	if m.activeID != prev {
		m.readSent = ""
		m.selected = ""
		m.typingOn = false
		m.replyTo = ""
		m.editOf = ""
		m.threadRoot = ""
		m.input.Placeholder = "message"
	}
	follow := m.selected == "" || m.activeID != prev
	if !follow {
		for i, msg := range m.messages {
			if msg.EventID == m.selected && i == len(m.messages)-1 {
				follow = true
				break
			}
		}
	}
	if m.activeID == "" {
		m.messages = nil
		m.members = nil
		m.receipts = nil
		m.power = storage.Power{}
		m.reactions = nil
		m.successor = ""
		m.selected = ""
		return
	}
	m.messages, _ = m.client.Messages(m.activeID)
	m.members, _ = m.client.Members(m.activeID)
	m.receipts, _ = m.client.DB().Receipts(m.activeID)
	m.power, _ = m.client.DB().Power(m.activeID)
	m.reactions, _ = m.client.DB().Reactions(m.activeID)
	m.successor = ""
	for _, room := range m.rooms {
		if room.ID == m.activeID {
			m.successor = room.Successor
			break
		}
	}
	found := false
	for _, msg := range m.messages {
		if msg.EventID == m.selected {
			found = true
			break
		}
	}
	if follow || !found {
		if n := len(m.messages); n > 0 {
			m.selected = m.messages[n-1].EventID
		} else {
			m.selected = ""
		}
	}
}

func (m Model) flat() []storage.Room {
	byID := make(map[string]storage.Room, len(m.rooms))
	for _, room := range m.rooms {
		byID[room.ID] = room
	}
	var out []storage.Room
	for _, line := range m.lines {
		if !line.Selectable() {
			continue
		}
		if room, ok := byID[line.RoomID]; ok {
			out = append(out, room)
		}
	}
	return out
}

func (m Model) isSwitcher(name string) bool {
	return matchKey(name, m.cfg.Keybindings.QuickSwitcher) || name == "cmd+k" || name == "super+k"
}

func matchKey(name, binding string) bool {
	return binding != "" && strings.EqualFold(name, binding)
}

// boundCommand matches a [keybindings.commands] chord. A plain key matches only
// when the room list is focused, so it does not eat a letter in the composer.
// A chord that contains "+" matches while typing, the same as reply and react.
func (m Model) boundCommand(name string) (string, bool) {
	for _, id := range command.IDs {
		binding := m.cfg.Keybindings.Commands[id]
		if !matchKey(name, binding) {
			continue
		}
		if !strings.Contains(binding, "+") && m.focus == focusInput {
			return "", false
		}
		return id, true
	}
	return "", false
}

func move(cur, delta, n int) int {
	if n <= 0 {
		return 0
	}
	next := cur + delta
	if next < 0 {
		return n - 1
	}
	if next >= n {
		return 0
	}
	return next
}

// View draws the three columns, or an overlay on top of them.
func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "nurimat\n" + m.status
	}
	main := m.mainView()
	if m.overlay == overlayNone {
		return main
	}
	box := m.overlayView()
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func (m Model) mainView() string {
	leftW, centerW, rightW, bodyH := m.columns()
	parts := make([]string, 0, 3)
	if leftW > 0 {
		parts = append(parts, ui.Pane(m.leftBody(leftW, bodyH), leftW, bodyH, m.theme.Border, m.theme.Background, m.theme.Foreground))
	}
	parts = append(parts, ui.Pane(m.centerBody(centerW, bodyH), centerW, bodyH, m.theme.Border, m.theme.Background, m.theme.Foreground))
	if rightW > 0 {
		parts = append(parts, ui.Pane(m.rightBody(rightW, bodyH), rightW, bodyH, m.theme.Border, m.theme.Background, m.theme.Foreground))
	}
	body := lipgloss.JoinHorizontal(lipgloss.Top, parts...)
	statusText := m.status
	if m.roomEncrypted() {
		statusText += " · encrypted"
	}
	if m.urlGrabbing() {
		statusText += " · url grabber on"
	}
	status := m.styles.Status.Width(m.width).Render(ui.Fit(statusText, m.width))
	return lipgloss.JoinVertical(lipgloss.Left, body, status)
}

func (m Model) columns() (left, center, right, bodyH int) {
	bodyH = m.height - 1
	if bodyH < 1 {
		bodyH = 1
	}
	total := m.width
	if total < 1 {
		return 0, 1, 0, bodyH
	}
	if m.cfg.UI.ShowRoomList {
		left = m.cfg.UI.RoomListWidth
	}
	if m.cfg.UI.ShowMembers {
		right = m.cfg.UI.MemberListWidth
	}
	center = total - left - right
	if center < 10 {
		need := 10 - center
		if right >= need {
			right -= need
			need = 0
		} else {
			need -= right
			right = 0
		}
		if need > 0 {
			if left > need {
				left -= need
			} else {
				left = 0
			}
		}
		center = total - left - right
	}
	if center < 1 {
		center = 1
	}
	return left, center, right, bodyH
}

func inner(outer int) int {
	if outer >= 3 {
		return outer - 2
	}
	if outer < 1 {
		return 1
	}
	return outer
}

func (m Model) leftBody(outerW, outerH int) string {
	w, h := inner(outerW), inner(outerH)
	byID := map[string]storage.Room{}
	for _, room := range m.rooms {
		byID[room.ID] = room
	}
	var rows []string
	selectable := 0
	cursorRow := 0
	for _, line := range m.lines {
		text := line.Text
		badge := false
		if line.Selectable() {
			if u, ok := m.unread[line.RoomID]; ok && u.Count > 0 {
				text += " (" + itoa(u.Count) + ")"
				badge = u.Highlight
			}
		}
		bg := m.theme.Background
		style := m.styles.Room
		if line.Selectable() && selectable == m.cursor {
			bg = m.theme.Selection
			style = m.styles.Selected
			cursorRow = len(rows)
		} else if badge {
			style = m.styles.Mention
		} else if line.Kind == matrix.LineSpace {
			style = m.styles.Header
		}
		prefix, marks := "", 0
		if line.Selectable() {
			prefix, marks = m.markPrefix(byID[line.RoomID], bg)
		}
		remain := w - marks
		if remain < 1 {
			remain = 1
		}
		switch line.Kind {
		case matrix.LineHeader:
			rows = append(rows, m.paint(m.styles.Header, line.Text, w))
		case matrix.LineGap:
			rows = append(rows, m.paint(m.styles.Room, "", w))
		case matrix.LineDim:
			rows = append(rows, m.paint(m.styles.Dim, line.Text, w))
		default:
			if line.Selectable() {
				selectable++
			}
			rows = append(rows, prefix+m.paint(style, text, remain))
		}
	}
	if h > 0 && len(rows) > h {
		start := 0
		if cursorRow >= h {
			start = cursorRow - h + 1
		}
		if start > len(rows)-h {
			start = len(rows) - h
		}
		rows = rows[start:]
	}
	return ui.Lines(rows, w, h)
}

func (m Model) rightBody(outerW, outerH int) string {
	w, h := inner(outerW), inner(outerH)
	rows := []string{m.styles.Header.Render(ui.Fit("Members", w))}
	if len(m.members) == 0 {
		rows = append(rows, m.styles.Dim.Render(ui.Fit("  —", w)))
	}
	for _, mem := range m.members {
		label := matrix.PresenceMark(mem.Presence) + matrix.SenderLabel(mem.DisplayName, mem.UserID)
		if m.ignored[mem.UserID] {
			label += " ignored"
		}
		rows = append(rows, m.presenceStyle(mem.Presence).Render(ui.Fit(label, w)))
	}
	return ui.Lines(rows, w, h)
}

func (m Model) centerBody(outerW, outerH int) string {
	w, h := inner(outerW), inner(outerH)
	rows := []string{m.roomHeading(w)}
	typing := m.typingText()
	reserved := 2
	if typing != "" {
		reserved = 3
	}
	msgH := h - reserved
	if msgH < 0 {
		msgH = 0
	}
	lines := m.transcript(w)
	sel := m.messageIndex()
	if msgH > 0 {
		first, last := -1, -1
		for i, line := range lines {
			if line.msg == sel {
				if first < 0 {
					first = i
				}
				last = i
			}
		}
		start := 0
		if len(lines) > msgH && last >= 0 {
			if last-first+1 > msgH {
				start = first
			} else {
				start = last - msgH + 1
			}
			if start < 0 {
				start = 0
			}
			if start > len(lines)-msgH {
				start = len(lines) - msgH
			}
		}
		end := start + msgH
		if end > len(lines) {
			end = len(lines)
		}
		for i := start; i < end; i++ {
			text := lines[i].text
			if w >= 2 {
				gutter := "  "
				if lines[i].msg == sel && (i == start || lines[i-1].msg != sel) {
					gutter = "› "
				}
				text = gutter + text
			}
			if lines[i].msg == sel {
				text = m.paint(m.styles.Selected, text, w)
			} else {
				text = m.paint(m.styles.Room, text, w)
			}
			rows = append(rows, text)
		}
		for len(rows) < h-reserved+1 {
			rows = append(rows, m.paint(m.styles.Room, "", w))
		}
	}
	if typing != "" {
		rows = append(rows, m.styles.Dim.Render(ui.Fit(typing, w)))
	}
	input := m.input
	input.Width = w
	if m.focus != focusInput {
		input.Blur()
	}
	rows = append(rows, composerLine(input, w, m.styles.Room))
	return ui.Lines(rows, w, h)
}

func (m Model) roomHeading(width int) string {
	if m.activeID == "" {
		return m.styles.Title.Render(ui.Fit("not connected", width))
	}
	var room storage.Room
	label := m.activeID
	for _, candidate := range m.rooms {
		if candidate.ID == m.activeID {
			room = candidate
			label = matrix.DisplayLabel(room)
			break
		}
	}
	if m.successor != "" {
		label += " · upgraded"
	}
	if m.threadRoot != "" {
		label += " · thread"
	}
	prefix, marks := m.markPrefix(room, m.theme.Background)
	remain := width - marks
	if remain < 1 {
		remain = 1
	}
	return prefix + m.paint(m.styles.Title, label, remain)
}

func (m Model) markPrefix(room storage.Room, bg lipgloss.Color) (string, int) {
	var parts []string
	if room.Encrypted {
		parts = append(parts, m.styles.EncryptMark.Background(bg).Render(ui.Diamond+" "))
	}
	if matrix.Favourite(room) {
		parts = append(parts, m.styles.FavMark.Background(bg).Render(ui.Diamond+" "))
	}
	prefix := strings.Join(parts, "")
	return prefix, lipgloss.Width(prefix)
}

func (m Model) paint(style lipgloss.Style, text string, width int) string {
	return style.Render(ui.Fit(text, width))
}

// styleComposer keeps the message field on the theme background. The text
// input otherwise resets to the terminal color.
func styleComposer(in textinput.Model, theme ui.Theme) textinput.Model {
	text := lipgloss.NewStyle().Foreground(theme.Foreground).Background(theme.Background)
	in.PromptStyle = text
	in.TextStyle = text
	in.PlaceholderStyle = lipgloss.NewStyle().Foreground(theme.Comment).Background(theme.Background)
	in.Cursor.Style = text
	in.Cursor.TextStyle = text
	return in
}

// composerLine draws the message field and pads the rest of the row with the
// theme background.
func composerLine(input textinput.Model, width int, pad lipgloss.Style) string {
	view := input.View()
	used := lipgloss.Width(view)
	if used >= width {
		return ui.Fit(view, width)
	}
	return view + pad.Render(strings.Repeat(" ", width-used))
}

type transcriptRow struct {
	msg  int
	text string
}

func (m Model) transcript(width int) []transcriptRow {
	visible := m.visibleMessages()
	if len(visible) == 0 {
		return nil
	}
	names := map[string]string{}
	byID := map[string]storage.Message{}
	for _, mem := range m.members {
		names[mem.UserID] = mem.DisplayName
	}
	for _, msg := range m.messages {
		byID[msg.EventID] = msg
	}
	readers := map[string][]string{}
	self := m.client.UserID()
	for _, receipt := range m.receipts {
		if receipt.UserID == self {
			continue
		}
		readers[receipt.EventID] = append(readers[receipt.EventID], matrix.SenderLabel(names[receipt.UserID], receipt.UserID))
	}
	contentW := width - 2
	if contentW < 1 {
		contentW = width
	}
	var out []transcriptRow
	for i, msg := range visible {
		label := matrix.SenderLabel(names[msg.Sender], msg.Sender)
		if msg.Mention {
			label = m.styles.Mention.Render(label)
		}
		head := label + ":"
		if m.cfg.UI.MessageStyle {
			head = messageHead(label, msg.MsgType)
		}
		if msg.ReplyTo != "" {
			parent := byID[msg.ReplyTo]
			parentLabel := matrix.SenderLabel(names[parent.Sender], parent.Sender)
			head += " " + matrix.QuoteLead(parentLabel, parent.Body)
		}
		lines := matrix.Layout(head, msg.Body, msg.Formatted, contentW)
		suffix := matrix.EditSuffix(msg.Edited)
		if msg.LocalPath != "" {
			suffix += " (" + msg.LocalPath + ")"
		}
		if m.threadRoot == "" {
			n := 0
			for _, other := range m.messages {
				if other.ThreadRoot == msg.EventID {
					n++
				}
			}
			if n > 0 {
				suffix += " (" + itoa(n) + " in thread)"
			}
		}
		suffix += matrix.ReactionSuffix(m.reactionCounts(msg.EventID)) + matrix.ReceiptSuffix(readers[msg.EventID])
		lines = addSuffix(lines, suffix)
		for _, line := range lines {
			out = append(out, transcriptRow{msg: i, text: line})
		}
	}
	return out
}

func messageHead(label, msgtype string) string {
	switch msgtype {
	case "m.emote":
		return "* " + label
	case "m.notice":
		return "[notice] " + label + ":"
	default:
		return label + ":"
	}
}

func addSuffix(rows []string, suffix string) []string {
	if suffix == "" {
		return rows
	}
	if len(rows) == 0 {
		return []string{strings.TrimSpace(suffix)}
	}
	last := rows[len(rows)-1]
	if strings.HasPrefix(last, "┌") || strings.HasPrefix(last, "│") || strings.HasPrefix(last, "└") {
		return append(rows, strings.TrimSpace(suffix))
	}
	rows[len(rows)-1] = last + suffix
	return rows
}

func itoa(n int) string {
	if n < 0 {
		return "0"
	}
	return fmt.Sprintf("%d", n)
}

func (m Model) overlayView() string {
	switch m.overlay {
	case overlayHelp:
		return m.helpBox()
	case overlayPalette:
		return m.listBox("Commands", m.paletteIn, commandTitles(m.commands), m.picked)
	case overlaySwitch:
		return m.listBox("Jump", m.switchIn, roomTitles(m.switchHit), m.picked)
	case overlayPrompt:
		return m.promptBox()
	case overlayPick:
		return m.pickBox()
	case overlayAbout:
		return m.aboutBox()
	case overlayFind:
		return m.listBox(m.findTitle, m.findIn, m.findItems, m.picked)
	default:
		return ""
	}
}

func (m Model) helpBox() string {
	k := m.cfg.Keybindings
	lines := []string{
		"Keys",
		"",
		formatKeyLine(k.ToggleRoomList, "hide the left sidebar"),
		formatKeyLine(k.ToggleMembers, "hide the right sidebar"),
		formatKeyLine(k.CommandPalette, "command palette"),
		formatKeyLine(k.QuickSwitcher+"  cmd+k", "quick switcher"),
		formatKeyLine("?", "this help"),
		formatKeyLine("q", "quit"),
		formatKeyLine(k.NextRoom, "next room"),
		formatKeyLine("j / k", "move in the room list"),
		formatKeyLine("space", "fold or unfold the selected space"),
		formatKeyLine(k.PrevMessage+" / "+k.NextMessage, "select a message"),
		formatKeyLine("[ / ]", "select a message, when the room list is focused"),
		formatKeyLine(k.Reply, "reply to the selected message"),
		formatKeyLine(k.Edit, "edit the selected message"),
		formatKeyLine(k.React, "react to the selected message"),
		formatKeyLine(k.Redact, "redact the selected message"),
		formatKeyLine("enter", "open a room, or send"),
	}
	for _, id := range command.IDs {
		chord := k.Commands[id]
		if chord == "" {
			continue
		}
		title := id
		if cmd, ok := m.registry.Get(id); ok && cmd.Title != "" {
			title = cmd.Title
		}
		lines = append(lines, formatKeyLine(chord, title))
	}
	lines = append(lines,
		"",
		"A cyan diamond marks an encrypted room. A yellow diamond marks a favourite.",
		"Recovery and SAS live in the palette.",
		"",
		"Esc closes this overlay.",
	)
	return m.styles.Overlay.Width(52).Render(strings.Join(lines, "\n"))
}

func (m Model) promptBox() string {
	title := m.promptIn.Placeholder
	in := m.promptIn
	in.Width = 46
	body := title + "\n\n" + in.View() + "\n\nEnter to continue · Esc to cancel"
	return m.styles.Overlay.Width(52).Render(body)
}

func (m Model) aboutBox() string {
	lines := []string{
		"NuriMat",
		Version(),
		"https://gitlab.com/nurinet/nurimat",
		"GPL-3.0-or-later",
	}
	return m.styles.Overlay.Render(strings.Join(lines, "\n"))
}

func (m Model) listBox(title string, input textinput.Model, items []string, picked int) string {
	in := input
	in.Width = 46
	var b strings.Builder
	b.WriteString(title)
	b.WriteString("\n\n")
	b.WriteString(in.View())
	b.WriteString("\n\n")
	if len(items) == 0 {
		b.WriteString(m.styles.Dim.Render("nothing matches"))
	}
	limit := len(items)
	if limit > 10 {
		limit = 10
	}
	start := 0
	if picked >= limit {
		start = picked - limit + 1
	}
	for i := start; i < len(items) && i < start+limit; i++ {
		line := ui.Fit(items[i], 46)
		if i == picked {
			line = m.styles.OverlayOn.Render(line)
		}
		if i > start || len(items) > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(line)
	}
	b.WriteString("\n\nEsc closes")
	return m.styles.Overlay.Width(52).Render(b.String())
}

func commandTitles(cmds []command.Command) []string {
	out := make([]string, len(cmds))
	for i, c := range cmds {
		out[i] = c.Title
	}
	return out
}

func roomTitles(rooms []storage.Room) []string {
	out := make([]string, len(rooms))
	for i, room := range rooms {
		out[i] = matrix.DisplayLabel(room)
	}
	return out
}

// BuiltinThemesDir finds the shipped themes directory.
func BuiltinThemesDir() string {
	candidates := []string{"themes", filepath.Join("..", "themes")}
	if exe, err := os.Executable(); err == nil {
		candidates = append([]string{
			filepath.Join(filepath.Dir(exe), "themes"),
			filepath.Join(filepath.Dir(exe), "..", "themes"),
		}, candidates...)
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			return c
		}
	}
	return "themes"
}
