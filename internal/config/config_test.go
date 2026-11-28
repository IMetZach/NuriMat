// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/IMetZach/NuriMat/internal/command"
)

func TestDefaultsWhenMissing(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, "cache"))

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.UseCommandIDs(command.IDs)
	if cfg.UI.Theme != "monokai-neon" || cfg.UI.RoomListWidth != 30 || cfg.UI.MemberListWidth != 24 {
		t.Fatalf("ui defaults: %+v", cfg.UI)
	}
	if !cfg.UI.ShowRoomList || !cfg.UI.ShowMembers || !cfg.UI.MessageStyle {
		t.Fatalf("visibility defaults: %+v", cfg.UI)
	}
	if cfg.Keybindings.QuickSwitcher != "ctrl+k" || cfg.Keybindings.ToggleMembers != "ctrl+shift+b" {
		t.Fatalf("keys: %+v", cfg.Keybindings)
	}
	if cfg.Keybindings.PrevMessage != "ctrl+[" || cfg.Keybindings.NextMessage != "ctrl+]" || cfg.Keybindings.Reply != "ctrl+r" || cfg.Keybindings.Edit != "ctrl+e" || cfg.Keybindings.React != "ctrl+y" || cfg.Keybindings.Redact != "ctrl+x" {
		t.Fatalf("message keys: %+v", cfg.Keybindings)
	}
	if cfg.Account.DeviceName != "nurimat" {
		t.Fatalf("device name: %q", cfg.Account.DeviceName)
	}
	if cfg.Features.URLGrabber {
		t.Fatal("url grabber defaults on")
	}
	if cfg.Paths.URLGrabber != "" || cfg.Paths.Messages != "" || cfg.Paths.State != "" || cfg.Paths.Cache != "" {
		t.Fatalf("paths: %+v", cfg.Paths)
	}
	if cfg.MCP.Enabled {
		t.Fatal("mcp defaults on")
	}
	state, err := cfg.StateDir()
	if err != nil {
		t.Fatal(err)
	}
	if state != AppStateDir() {
		t.Fatalf("empty state path: %s", state)
	}
	if cfg.Keybindings.Commands["kick"] != "" || cfg.Keybindings.Commands["about"] != "" {
		t.Fatalf("command chords should start empty: %+v", cfg.Keybindings.Commands)
	}
}

func TestPartialFileKeepsDefaults(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	path := filepath.Join(AppConfigDir(), "config.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("[ui]\ntheme = \"other\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.UseCommandIDs(command.IDs)
	if cfg.UI.Theme != "other" {
		t.Fatalf("theme: %q", cfg.UI.Theme)
	}
	if !cfg.UI.ShowRoomList || cfg.UI.RoomListWidth != 30 || cfg.Keybindings.CommandPalette != "ctrl+p" {
		t.Fatalf("defaults overwritten: %+v %+v", cfg.UI, cfg.Keybindings)
	}
}

func TestSaveOmitsPassword(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	path := filepath.Join(AppConfigDir(), "config.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("password = \"secret\"\n\n[account]\nhomeserver = \"https://matrix.example.org\"\nuser_id = \"@user:example.org\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.UseCommandIDs(command.IDs)
	cfg.UI.ShowMembers = false
	cfg.Paths.URLGrabber = "~/NuriNet/NuriMat"
	cfg.Paths.Messages = "/tmp/nurimat-messages"
	cfg.Paths.State = "/tmp/nurimat-state"
	cfg.MCP.Enabled = true
	cfg.Keybindings.Commands["kick"] = "ctrl+shift+k"
	cfg.Keybindings.Commands["close-thread"] = "ctrl+shift+t"
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(got), "secret") || strings.Contains(string(got), "password =") {
		t.Fatalf("password leaked into config:\n%s", got)
	}
	again, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	again.UseCommandIDs(command.IDs)
	if again.UI.ShowMembers || again.Account.UserID != "@user:example.org" {
		t.Fatalf("round trip: %+v", again)
	}
	if again.Keybindings.Commands["kick"] != "ctrl+shift+k" || again.Keybindings.Commands["close-thread"] != "ctrl+shift+t" || again.Keybindings.Commands["about"] != "" || again.Keybindings.Commands["save-message"] != "" {
		t.Fatalf("command chords: %+v", again.Keybindings.Commands)
	}
	if again.Paths.URLGrabber != "~/NuriNet/NuriMat" || again.Paths.Messages != "/tmp/nurimat-messages" || again.Paths.State != "/tmp/nurimat-state" {
		t.Fatalf("paths: %+v", again.Paths)
	}
	if !again.MCP.Enabled {
		t.Fatal("mcp enabled did not round-trip")
	}
}

func TestMissingMCPStaysOff(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("[account]\nhomeserver = \"example.org\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MCP.Enabled {
		t.Fatal("missing mcp table enabled the server")
	}
	if cfg.Path != path || cfg.ConfigDir != dir {
		t.Fatalf("config path: %s dir %s", cfg.Path, cfg.ConfigDir)
	}
}

func TestStatePathIsUsed(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "state")
	path := filepath.Join(dir, "config.toml")
	body := "[paths]\nstate = " + strconv.Quote(state) + "\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := cfg.StateDir()
	if err != nil {
		t.Fatal(err)
	}
	if got != state {
		t.Fatalf("state dir: %s", got)
	}
}
