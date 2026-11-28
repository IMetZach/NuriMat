// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"

	"github.com/IMetZach/NuriMat/internal/storage"
)

const maxMediaBytes = 32 << 20

func (c *Client) mediaRoot() string {
	c.mu.Lock()
	dir := c.cacheDir
	c.mu.Unlock()
	if dir != "" {
		return dir
	}
	return storage.CacheDir()
}

// UploadFile sends a local file as m.image, m.audio, m.video, or m.file and records its path.
func (c *Client) UploadFile(ctx context.Context, roomID, path string) error {
	c.mu.Lock()
	mx := c.mx
	self := c.userID
	c.mu.Unlock()
	if mx == nil {
		return errors.New("not connected")
	}
	if room, err := c.db.Room(roomID); err == nil && room.Successor != "" {
		return errors.New("this room was upgraded to " + room.Successor)
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Size() > maxMediaBytes {
		return errors.New("file is larger than 32MiB")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	name := safeFileName(filepath.Base(path))
	kind := msgtypeFor(name, http.DetectContentType(data))
	uploaded, err := mx.UploadBytesWithName(ctx, data, http.DetectContentType(data), name)
	if err != nil {
		return err
	}
	content := &event.MessageEventContent{
		MsgType: event.MessageType(kind),
		Body:    name,
		URL:     id.ContentURIString(uploaded.ContentURI.String()),
	}
	resp, err := c.dispatchSend(ctx, mx, roomID, event.EventMessage, content)
	if err != nil {
		return err
	}
	eventID := resp.EventID.String()
	if eventID == "" {
		eventID = "local-file"
	}
	if err := c.db.UpsertMessage(storage.Message{
		RoomID:    roomID,
		EventID:   eventID,
		Sender:    self,
		Body:      name,
		MsgType:   kind,
		Timestamp: time.Now().UnixMilli(),
		URL:       uploaded.ContentURI.String(),
		LocalPath: path,
	}); err != nil {
		return err
	}
	c.emit(UIEvent{Kind: EventSynced})
	return nil
}

// DownloadFile writes an event's mxc content into the cache and stores that path.
func (c *Client) DownloadFile(ctx context.Context, roomID, eventID string) (string, error) {
	c.mu.Lock()
	mx := c.mx
	c.mu.Unlock()
	if mx == nil {
		return "", errors.New("not connected")
	}
	messages, err := c.db.ListMessages(roomID)
	if err != nil {
		return "", err
	}
	var msg storage.Message
	found := false
	for _, item := range messages {
		if item.EventID == eventID {
			msg = item
			found = true
			break
		}
	}
	if !found || msg.URL == "" {
		return "", errors.New("that message has no file")
	}
	if msg.LocalPath != "" {
		if _, err := os.Stat(msg.LocalPath); err == nil {
			return msg.LocalPath, nil
		}
	}
	uri, err := id.ParseContentURI(msg.URL)
	if err != nil {
		return "", err
	}
	resp, err := mx.Download(ctx, uri)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	dir := filepath.Join(c.mediaRoot(), "media")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := safeFileName(msg.Body)
	if name == "file" {
		name = safeFileName(eventID)
	}
	dest := filepath.Join(dir, safeFileName(eventID)+"-"+name)
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := io.Copy(f, io.LimitReader(resp.Body, maxMediaBytes)); err != nil {
		return "", err
	}
	if err := c.db.SetLocalPath(roomID, eventID, dest); err != nil {
		return "", err
	}
	c.emit(UIEvent{Kind: EventSynced})
	return dest, nil
}

func safeFileName(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	if name == "." || name == string(filepath.Separator) || name == "" {
		return "file"
	}
	var b strings.Builder
	for _, r := range name {
		if r < 32 || strings.ContainsRune(`/\:*?"<>|`, r) {
			b.WriteByte('_')
			continue
		}
		b.WriteRune(r)
	}
	if b.Len() == 0 {
		return "file"
	}
	return b.String()
}

func msgtypeFor(name, contentType string) string {
	contentType = strings.ToLower(contentType)
	switch {
	case strings.HasPrefix(contentType, "image/"):
		return "m.image"
	case strings.HasPrefix(contentType, "audio/"):
		return "m.audio"
	case strings.HasPrefix(contentType, "video/"):
		return "m.video"
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
		return "m.image"
	case ".mp3", ".ogg", ".wav", ".m4a", ".flac":
		return "m.audio"
	case ".mp4", ".webm", ".mov", ".mkv":
		return "m.video"
	default:
		return "m.file"
	}
}
