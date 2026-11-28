// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

// Package mcp is the stdio Model Context Protocol server.
// The SDK is github.com/modelcontextprotocol/go-sdk (Apache-2.0, residual MIT).
package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/IMetZach/NuriMat/internal/config"
	"github.com/IMetZach/NuriMat/internal/matrix"
)

// ErrDisabled means a headless launch was asked for while [mcp] enabled is false.
var ErrDisabled = errors.New("MCP is disabled")

// Check reports whether a headless launch may start. A false result is the
// reason a headless process exits before the terminal UI.
func Check(enabled bool) error {
	if !enabled {
		return ErrDisabled
	}
	return nil
}

type bridge struct {
	client  *matrix.Client
	account config.Account
}

// Serve speaks MCP on stdin and stdout until ctx ends. Logs stay with logger.
func Serve(ctx context.Context, client *matrix.Client, account config.Account, version string, logger *slog.Logger) error {
	if version == "" {
		version = "unknown"
	}
	b := &bridge{client: client, account: account}
	server := mcp.NewServer(&mcp.Implementation{Name: "nurimat", Version: version}, &mcp.ServerOptions{
		Logger:       logger,
		Instructions: "NuriMat local Matrix tools. The password for login is an argument and is not written to config.toml.",
	})
	b.register(server)
	return server.Run(ctx, &mcp.StdioTransport{})
}

func (b *bridge) register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{Name: "status", Description: "Homeserver, user id, device id, and whether sync is running."}, b.status)
	mcp.AddTool(server, &mcp.Tool{Name: "list_rooms", Description: "Stored rooms: id, label, direct, and encrypted."}, b.listRooms)
	mcp.AddTool(server, &mcp.Tool{Name: "list_messages", Description: "Recent messages in one room."}, b.listMessages)
	mcp.AddTool(server, &mcp.Tool{Name: "list_members", Description: "Joined members of one room."}, b.listMembers)
	mcp.AddTool(server, &mcp.Tool{Name: "send_message", Description: "Send m.text. A body starting with /me is an emote. A body starting with /notice is a notice."}, b.sendMessage)
	mcp.AddTool(server, &mcp.Tool{Name: "join_room", Description: "Join a room by id or alias."}, b.joinRoom)
	mcp.AddTool(server, &mcp.Tool{Name: "leave_room", Description: "Leave a room. A direct chat is also dropped from m.direct."}, b.leaveRoom)
	mcp.AddTool(server, &mcp.Tool{Name: "login", Description: "Password login. The password is not written to config.toml."}, b.login)
}

type statusOut struct {
	Homeserver string `json:"homeserver"`
	UserID     string `json:"user_id"`
	DeviceID   string `json:"device_id"`
	Syncing    bool   `json:"syncing"`
}

func (b *bridge) status(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, statusOut, error) {
	out := statusOut{Syncing: b.client.Syncing()}
	if sess, err := b.client.Session(); err == nil {
		out.Homeserver = sess.Homeserver
		out.UserID = sess.UserID
		out.DeviceID = sess.DeviceID
	}
	if out.UserID == "" {
		out.UserID = b.client.UserID()
	}
	return textResult(out), out, nil
}

type roomView struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Direct    bool   `json:"direct"`
	Encrypted bool   `json:"encrypted"`
}

type roomsOut struct {
	Rooms []roomView `json:"rooms"`
}

func (b *bridge) listRooms(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, roomsOut, error) {
	rooms, err := b.rooms()
	if err != nil {
		return toolErr[roomsOut](err)
	}
	out := roomsOut{Rooms: rooms}
	return textResult(out), out, nil
}

func (b *bridge) rooms() ([]roomView, error) {
	rooms, err := b.client.Rooms()
	if err != nil {
		return nil, err
	}
	members, err := b.client.DB().ListMembers()
	if err != nil {
		return nil, err
	}
	rooms = matrix.WithDMNames(rooms, b.client.UserID(), members)
	out := make([]roomView, 0, len(rooms))
	for _, room := range rooms {
		out = append(out, roomView{
			ID:        room.ID,
			Label:     matrix.RoomLabel(room),
			Direct:    room.Direct,
			Encrypted: room.Encrypted,
		})
	}
	return out, nil
}

type roomIn struct {
	RoomID string `json:"room_id" jsonschema:"room id"`
}

type messageView struct {
	ID     string `json:"id"`
	Sender string `json:"sender"`
	Body   string `json:"body"`
	Type   string `json:"msgtype"`
}

type messagesIn struct {
	RoomID string `json:"room_id" jsonschema:"room id"`
	Limit  int    `json:"limit,omitempty" jsonschema:"how many recent messages, default 30"`
}

type messagesOut struct {
	Messages []messageView `json:"messages"`
}

func (b *bridge) listMessages(_ context.Context, _ *mcp.CallToolRequest, in messagesIn) (*mcp.CallToolResult, messagesOut, error) {
	if strings.TrimSpace(in.RoomID) == "" {
		return toolErr[messagesOut](errors.New("room_id required"))
	}
	msgs, err := b.client.Messages(in.RoomID)
	if err != nil {
		return toolErr[messagesOut](err)
	}
	limit := in.Limit
	if limit <= 0 {
		limit = 30
	}
	if limit > 100 {
		limit = 100
	}
	if len(msgs) > limit {
		msgs = msgs[len(msgs)-limit:]
	}
	out := messagesOut{Messages: make([]messageView, 0, len(msgs))}
	for _, msg := range msgs {
		out.Messages = append(out.Messages, messageView{
			ID:     msg.EventID,
			Sender: msg.Sender,
			Body:   msg.Body,
			Type:   msg.MsgType,
		})
	}
	return textResult(out), out, nil
}

type memberView struct {
	UserID      string `json:"user_id"`
	DisplayName string `json:"display_name"`
}

type membersOut struct {
	Members []memberView `json:"members"`
}

func (b *bridge) listMembers(_ context.Context, _ *mcp.CallToolRequest, in roomIn) (*mcp.CallToolResult, membersOut, error) {
	if strings.TrimSpace(in.RoomID) == "" {
		return toolErr[membersOut](errors.New("room_id required"))
	}
	members, err := b.client.Members(in.RoomID)
	if err != nil {
		return toolErr[membersOut](err)
	}
	out := membersOut{Members: make([]memberView, 0, len(members))}
	for _, mem := range members {
		out.Members = append(out.Members, memberView{UserID: mem.UserID, DisplayName: mem.DisplayName})
	}
	return textResult(out), out, nil
}

type sendIn struct {
	RoomID string `json:"room_id" jsonschema:"room id"`
	Body   string `json:"body" jsonschema:"message text"`
}

type sendOut struct {
	RoomID string `json:"room_id"`
}

func (b *bridge) sendMessage(ctx context.Context, _ *mcp.CallToolRequest, in sendIn) (*mcp.CallToolResult, sendOut, error) {
	if strings.TrimSpace(in.RoomID) == "" || strings.TrimSpace(in.Body) == "" {
		return toolErr[sendOut](errors.New("room_id and body required"))
	}
	if err := b.client.Send(ctx, in.RoomID, in.Body); err != nil {
		return toolErr[sendOut](err)
	}
	out := sendOut{RoomID: in.RoomID}
	return textResult(out), out, nil
}

type joinIn struct {
	Room string `json:"room" jsonschema:"room id or alias"`
}

type joinOut struct {
	RoomID string `json:"room_id"`
}

func (b *bridge) joinRoom(ctx context.Context, _ *mcp.CallToolRequest, in joinIn) (*mcp.CallToolResult, joinOut, error) {
	if strings.TrimSpace(in.Room) == "" {
		return toolErr[joinOut](errors.New("room required"))
	}
	id, err := b.client.Join(ctx, in.Room)
	if err != nil {
		return toolErr[joinOut](err)
	}
	out := joinOut{RoomID: id}
	return textResult(out), out, nil
}

func (b *bridge) leaveRoom(ctx context.Context, _ *mcp.CallToolRequest, in roomIn) (*mcp.CallToolResult, sendOut, error) {
	if strings.TrimSpace(in.RoomID) == "" {
		return toolErr[sendOut](errors.New("room_id required"))
	}
	if err := b.client.Leave(ctx, in.RoomID); err != nil {
		return toolErr[sendOut](err)
	}
	out := sendOut{RoomID: in.RoomID}
	return textResult(out), out, nil
}

type loginIn struct {
	Password string `json:"password" jsonschema:"password; not stored in config.toml"`
}

type loginOut struct {
	UserID string `json:"user_id"`
}

func (b *bridge) login(ctx context.Context, _ *mcp.CallToolRequest, in loginIn) (*mcp.CallToolResult, loginOut, error) {
	if in.Password == "" {
		return toolErr[loginOut](errors.New("password required"))
	}
	if strings.TrimSpace(b.account.UserID) == "" {
		return toolErr[loginOut](errors.New("user id required in config.toml"))
	}
	if err := b.client.Login(ctx, b.account.Homeserver, b.account.UserID, in.Password); err != nil {
		return toolErr[loginOut](err)
	}
	out := loginOut{UserID: b.client.UserID()}
	return textResult(out), out, nil
}

func textResult(out any) *mcp.CallToolResult {
	raw, err := json.Marshal(out)
	if err != nil {
		raw = []byte("{}")
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(raw)}}}
}

func toolErr[Out any](err error) (*mcp.CallToolResult, Out, error) {
	var zero Out
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
	}, zero, nil
}
