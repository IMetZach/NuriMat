// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/IMetZach/NuriMat/internal/config"
	"github.com/IMetZach/NuriMat/internal/matrix"
	"github.com/IMetZach/NuriMat/internal/storage"
)

func TestHeadlessDisabled(t *testing.T) {
	err := Check(false)
	if !errors.Is(err, ErrDisabled) {
		t.Fatalf("err: %v", err)
	}
	if Check(true) != nil {
		t.Fatal("enabled check failed")
	}
}

func TestListRooms(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "nurimat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.EnsureRoom("!lounge:example.org"); err != nil {
		t.Fatal(err)
	}
	if err := db.SetRoomName("!lounge:example.org", "Lounge"); err != nil {
		t.Fatal(err)
	}
	client := matrix.New(db, nil, "nurimat")
	t.Cleanup(client.Stop)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	clientRead, serverWrite := io.Pipe()
	serverRead, clientWrite := io.Pipe()
	t.Cleanup(func() {
		clientRead.Close()
		serverWrite.Close()
		serverRead.Close()
		clientWrite.Close()
	})

	b := &bridge{client: client, account: config.Account{UserID: "@me:example.org"}}
	server := mcp.NewServer(&mcp.Implementation{Name: "nurimat", Version: "test"}, nil)
	b.register(server)
	go func() {
		_ = server.Run(ctx, &mcp.IOTransport{Reader: serverRead, Writer: serverWrite})
	}()

	session, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "test"}, nil).Connect(ctx, &mcp.IOTransport{
		Reader: clientRead,
		Writer: clientWrite,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })

	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_rooms"})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError || len(res.Content) == 0 {
		t.Fatalf("result: %+v", res)
	}
	text, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("content: %T", res.Content[0])
	}
	var out roomsOut
	if err := json.Unmarshal([]byte(text.Text), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Rooms) != 1 || out.Rooms[0].ID != "!lounge:example.org" || out.Rooms[0].Label != "Lounge" {
		t.Fatalf("rooms: %+v", out.Rooms)
	}
}
