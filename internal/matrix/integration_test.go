// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/IMetZach/NuriMat/internal/storage"
)

// TestIntegrationLoginSyncSend talks to a real homeserver only when asked.
// Set NURIMAT_INTEGRATION=1 and NURIMAT_HOMESERVER, NURIMAT_USER, NURIMAT_PASSWORD.
// The password stays in the environment.
func TestIntegrationLoginSyncSend(t *testing.T) {
	if os.Getenv("NURIMAT_INTEGRATION") != "1" {
		t.Skip("set NURIMAT_INTEGRATION=1 to log in and send")
	}
	homeserver := os.Getenv("NURIMAT_HOMESERVER")
	user := os.Getenv("NURIMAT_USER")
	password := os.Getenv("NURIMAT_PASSWORD")
	if homeserver == "" || user == "" || password == "" {
		t.Fatal("NURIMAT_HOMESERVER, NURIMAT_USER, and NURIMAT_PASSWORD are required")
	}
	db, err := storage.Open(filepath.Join(t.TempDir(), "nurimat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	client := New(db, nil, "nurimat-integration")
	t.Cleanup(client.Stop)
	ctx := client.Context()
	if err := client.Login(ctx, homeserver, user, password); err != nil {
		t.Fatal(err)
	}
	waitForSync(t, db)
	roomID, err := client.CreateRoom(ctx, "nurimat integration")
	if err != nil {
		t.Fatal(err)
	}
	const body = "nurimat integration"
	if err := client.Send(ctx, roomID, body); err != nil {
		t.Fatal(err)
	}
	msgs, err := db.ListMessages(roomID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, msg := range msgs {
		if msg.Body == body && msg.MsgType == "m.text" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("sent message was not stored: %+v", msgs)
	}
}

func waitForSync(t *testing.T, db *storage.DB) {
	t.Helper()
	deadline := time.Now().Add(45 * time.Second)
	for time.Now().Before(deadline) {
		token, err := db.LoadNextBatch()
		if err != nil {
			t.Fatal(err)
		}
		if token != "" {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatal("sync did not finish")
}
