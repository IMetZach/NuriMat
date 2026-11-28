// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/IMetZach/NuriMat/internal/storage"
)

var urlPattern = regexp.MustCompile(`(?i)\bhttps?://[^\s<>"']+`)

// UseURLGrabber sets the default for rooms that have no explicit choice.
func (c *Client) UseURLGrabber(on bool) {
	c.mu.Lock()
	c.urlGrabDefault = on
	c.mu.Unlock()
}

// Grabbing reports whether this room appends URLs. A space never does.
// An explicit row wins over the config default.
func (c *Client) Grabbing(room storage.Room) bool {
	if room.Space {
		return false
	}
	on, found, err := c.db.URLGrab(room.ID)
	if err == nil && found {
		return on
	}
	c.mu.Lock()
	fallback := c.urlGrabDefault
	c.mu.Unlock()
	return fallback
}

// ToggleURLGrab flips the explicit choice for one room and returns the new state.
func (c *Client) ToggleURLGrab(room storage.Room) (bool, error) {
	if room.ID == "" {
		return false, errors.New("no room open")
	}
	if room.Space {
		return false, errors.New("a space is not a chat")
	}
	next := !c.Grabbing(room)
	if err := c.db.SetURLGrab(room.ID, next); err != nil {
		return false, err
	}
	return next, nil
}

func (c *Client) grabURLs(roomID, body string) {
	if roomID == "" || body == "" || body == "[encrypted]" {
		return
	}
	found := ExtractURLs(body)
	if len(found) == 0 {
		return
	}
	room, err := c.db.Room(roomID)
	if err != nil || room.Space {
		return
	}
	if !c.Grabbing(room) {
		return
	}
	label := c.channelLabel(room)
	if err := c.appendGrabbed(room, label, found); err != nil && c.log != nil {
		c.log.Info("url grabber", "err", err)
	}
}

func (c *Client) channelLabel(room storage.Room) string {
	members, err := c.db.ListMembers()
	if err != nil {
		return RoomLabel(room)
	}
	named := WithDMNames([]storage.Room{room}, c.UserID(), members)
	if len(named) == 1 {
		return RoomLabel(named[0])
	}
	return RoomLabel(room)
}

func (c *Client) appendGrabbed(room storage.Room, label string, urls []string) error {
	dir, err := c.grabDirectory()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	stem, err := c.grabStem(room, label, dir)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, stem+".txt")
	return appendNewURLs(path, urls)
}

func (c *Client) grabStem(room storage.Room, label, dir string) (string, error) {
	if name, ok, err := c.db.URLFile(room.ID); err != nil {
		return "", err
	} else if ok && name != "" {
		return name, nil
	}
	owners, err := c.db.URLFileOwners()
	if err != nil {
		return "", err
	}
	stem := ChooseStem(label, room.ID, owners, func(name string) bool {
		_, err := os.Stat(filepath.Join(dir, name+".txt"))
		return err == nil
	})
	if err := c.db.SetURLFile(room.ID, stem); err != nil {
		return "", err
	}
	return stem, nil
}

// UseSaveDirs sets the URL grabber directory and the saved-message directory.
// An empty message directory uses the grabber directory. An empty grabber
// directory uses GrabDir.
func (c *Client) UseSaveDirs(grab, messages string) {
	c.mu.Lock()
	c.grabDir = strings.TrimSpace(grab)
	c.messageDir = strings.TrimSpace(messages)
	c.mu.Unlock()
}

func (c *Client) grabDirectory() (string, error) {
	c.mu.Lock()
	dir := c.grabDir
	c.mu.Unlock()
	if dir != "" {
		return dir, nil
	}
	return GrabDir()
}

func (c *Client) messageDirectory() (string, error) {
	c.mu.Lock()
	dir := c.messageDir
	if dir == "" {
		dir = c.grabDir
	}
	c.mu.Unlock()
	if dir != "" {
		return dir, nil
	}
	return GrabDir()
}

// GrabDir is $HOME/NuriNet/NuriMat.
func GrabDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "NuriNet", "NuriMat"), nil
}

// ResolveDir expands a configured directory. Empty uses GrabDir. A leading
// ~ is the home directory. A relative path is inside the home directory.
func ResolveDir(custom string) (string, error) {
	custom = strings.TrimSpace(custom)
	if custom == "" {
		return GrabDir()
	}
	if custom == "~" || strings.HasPrefix(custom, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if custom == "~" {
			return home, nil
		}
		return filepath.Clean(filepath.Join(home, custom[2:])), nil
	}
	if filepath.IsAbs(custom) {
		return filepath.Clean(custom), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Clean(filepath.Join(home, custom)), nil
}

// ExtractURLs returns http and https URLs in the order they appear.
func ExtractURLs(body string) []string {
	raw := urlPattern.FindAllString(body, -1)
	if len(raw) == 0 {
		return nil
	}
	out := make([]string, 0, len(raw))
	seen := map[string]bool{}
	for _, item := range raw {
		item = strings.TrimRight(item, ".,;:!?)]}")
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

// FileStem is a single path segment for a channel name.
func FileStem(label, roomID string) string {
	stem := sanitizeStem(label)
	if stem == "" || stem == "." || stem == ".." {
		stem = sanitizeStem(roomID)
	}
	if stem == "" {
		return "room"
	}
	return stem
}

// ChooseStem picks the file stem for a room. An existing assignment is kept.
// A stem already used by another room, or a file this room does not own, gains the room id.
func ChooseStem(label, roomID string, owned map[string]string, exists func(string) bool) string {
	for name, owner := range owned {
		if owner == roomID && name != "" {
			return name
		}
	}
	stem := FileStem(label, roomID)
	owner, taken := owned[stem]
	if (taken && owner != roomID) || (!taken && exists != nil && exists(stem)) {
		extra := sanitizeStem(roomID)
		if extra == "" {
			extra = "room"
		}
		stem = stem + "-" + extra
	}
	return stem
}

func sanitizeStem(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(`/\:<>"|?*`, r) {
			b.WriteByte('-')
			continue
		}
		b.WriteRune(r)
	}
	out := strings.Trim(b.String(), " .-")
	runes := []rune(out)
	if len(runes) > 80 {
		out = string(runes[:80])
		out = strings.TrimRight(out, " .-")
	}
	if !utf8.ValidString(out) {
		return ""
	}
	return out
}

func appendNewURLs(path string, urls []string) error {
	seen := map[string]bool{}
	if raw, err := os.ReadFile(path); err == nil {
		for _, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(line)
			if line != "" {
				seen[line] = true
			}
		}
	}
	var fresh []string
	for _, item := range urls {
		item = strings.TrimSpace(item)
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		fresh = append(fresh, item)
	}
	if len(fresh) == 0 {
		return nil
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, item := range fresh {
		if _, err := f.WriteString(item + "\n"); err != nil {
			return err
		}
	}
	return nil
}
