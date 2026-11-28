// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"
	"go.mau.fi/util/dbutil"
	"maunium.net/go/mautrix/crypto"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
	"maunium.net/go/mautrix/sqlstatestore"

	"github.com/IMetZach/NuriMat/internal/storage"
)

func TestCrossSignedThreshold(t *testing.T) {
	if CrossSigned(id.TrustStateUnset) || CrossSigned(id.TrustStateUnknownDevice) || CrossSigned(id.TrustStateCrossSignedUntrusted) {
		t.Fatal("unverified devices must not count as cross-signed")
	}
	if !CrossSigned(id.TrustStateCrossSignedTOFU) || !CrossSigned(id.TrustStateCrossSignedVerified) || !CrossSigned(id.TrustStateVerified) {
		t.Fatal("cross-signed devices must count as trusted")
	}
}

func TestSASText(t *testing.T) {
	got := sasText([]rune{'🐶', '🐱'}, []string{"dog", "cat"}, []int{1, 2, 3})
	want := "SAS 🐶 dog 🐱 cat 1 2 3"
	if got != want {
		t.Fatalf("sas text %q", got)
	}
}

func TestMarkUntrusted(t *testing.T) {
	ev := &event.Event{
		Content: event.Content{Parsed: &event.MessageEventContent{Body: "hello"}},
		Mautrix: event.MautrixInfo{WasEncrypted: true, TrustState: id.TrustStateUnknownDevice},
	}
	markUntrusted(ev)
	if ev.Content.AsMessage().Body != "untrusted hello" {
		t.Fatalf("body %q", ev.Content.AsMessage().Body)
	}
	trusted := &event.Event{
		Content: event.Content{Parsed: &event.MessageEventContent{Body: "hello"}},
		Mautrix: event.MautrixInfo{WasEncrypted: true, TrustState: id.TrustStateCrossSignedVerified},
	}
	markUntrusted(trusted)
	if trusted.Content.AsMessage().Body != "hello" {
		t.Fatalf("trusted body %q", trusted.Content.AsMessage().Body)
	}
}

func TestPickleKeyStaysOutOfConfig(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "nurimat.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	first, err := db.PickleKey()
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 32 {
		t.Fatalf("pickle length %d", len(first))
	}
	second, err := db.PickleKey()
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatal("pickle key changed")
	}
	roomID := "!room:example"
	if err := db.SetEncrypted(roomID, true); err != nil {
		t.Fatal(err)
	}
	room, err := db.Room(roomID)
	if err != nil {
		t.Fatal(err)
	}
	if !room.Encrypted {
		t.Fatal("room was not marked encrypted")
	}
}

func TestCryptoStoreUpgrade(t *testing.T) {
	dir := t.TempDir()
	store, err := openCryptoDB(filepath.Join(dir, "crypto.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	log := dbutil.ZeroLogger(zerolog.Nop())
	state := sqlstatestore.NewSQLStateStore(store, log, false)
	if err := state.Upgrade(context.Background()); err != nil {
		t.Fatal(err)
	}
	cryptoStore := crypto.NewSQLCryptoStore(store, log, "@user:example", "DEVICE", []byte("pickle-key-32-bytes-minimum!!"))
	if err := cryptoStore.DB.Upgrade(context.Background()); err != nil {
		t.Fatal(err)
	}
}
