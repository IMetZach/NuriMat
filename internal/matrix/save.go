// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/IMetZach/NuriMat/internal/storage"
)

// SaveMessage writes one message to <message id>.txt in the message directory.
// Saving the same message again replaces the file.
func (c *Client) SaveMessage(msg storage.Message) (string, error) {
	name, err := MessageFileName(msg.EventID)
	if err != nil {
		return "", err
	}
	dir, err := c.messageDirectory()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(MessageText(msg)), 0o600); err != nil {
		return "", err
	}
	return path, nil
}

// MessageFileName is the event id plus .txt. A slash would leave the directory, so that id is refused.
func MessageFileName(eventID string) (string, error) {
	id := strings.TrimSpace(eventID)
	if id == "" || id == "." || id == ".." {
		return "", errors.New("message has no id")
	}
	if strings.ContainsRune(id, '/') || strings.ContainsRune(id, '\\') || strings.ContainsRune(id, 0) {
		return "", errors.New("message id is not a file name")
	}
	name := id + ".txt"
	if filepath.Base(name) != name {
		return "", errors.New("message id is not a file name")
	}
	return name, nil
}

// MessageText is the file body for a saved message.
func MessageText(msg storage.Message) string {
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\nRoom: %s\nEvent: %s\n", msg.Sender, msg.RoomID, msg.EventID)
	if msg.Timestamp > 0 {
		fmt.Fprintf(&b, "Time: %s\n", time.UnixMilli(msg.Timestamp).UTC().Format(time.RFC3339))
	}
	b.WriteByte('\n')
	b.WriteString(msg.Body)
	if !strings.HasSuffix(msg.Body, "\n") {
		b.WriteByte('\n')
	}
	return b.String()
}
