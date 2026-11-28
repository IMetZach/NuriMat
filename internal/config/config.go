// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/knadh/koanf/parsers/toml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

// Config is the nurimat application configuration. The password is never a field.
type Config struct {
	UI          UIConfig    `koanf:"ui"`
	Keybindings Keybindings `koanf:"keybindings"`
	Account     Account     `koanf:"account"`
	Features    Features    `koanf:"features"`
	Paths       Paths       `koanf:"paths"`
	MCP         MCP         `koanf:"mcp"`
	ConfigDir   string      `koanf:"-"`
	SharedDir   string      `koanf:"-"`
	Path        string      `koanf:"-"`
	CommandIDs  []string    `koanf:"-"`
}

// UIConfig is the terminal layout.
type UIConfig struct {
	Theme           string `koanf:"theme"`
	RoomListWidth   int    `koanf:"room_list_width"`
	MemberListWidth int    `koanf:"member_list_width"`
	ShowRoomList    bool   `koanf:"show_room_list"`
	ShowMembers     bool   `koanf:"show_members"`
	MessageStyle    bool   `koanf:"message_style"`
}

// Keybindings are the global chords. Values are Bubble Tea key names.
type Keybindings struct {
	CommandPalette string            `koanf:"command_palette"`
	QuickSwitcher  string            `koanf:"quick_switcher"`
	ToggleRoomList string            `koanf:"toggle_room_list"`
	ToggleMembers  string            `koanf:"toggle_members"`
	NextRoom       string            `koanf:"next_room"`
	PrevMessage    string            `koanf:"prev_message"`
	NextMessage    string            `koanf:"next_message"`
	Reply          string            `koanf:"reply"`
	React          string            `koanf:"react"`
	Redact         string            `koanf:"redact"`
	Edit           string            `koanf:"edit"`
	Commands       map[string]string `koanf:"commands"`
}

// Account identifies the homeserver. Password is prompted and stored only as an access token.
type Account struct {
	Homeserver string `koanf:"homeserver"`
	UserID     string `koanf:"user_id"`
	DeviceName string `koanf:"device_name"`
}

// Features records later-phase switches. Phase 0 does not turn encryption on.
type Features struct {
	Encryption bool `koanf:"encryption"`
	Typing     bool `koanf:"typing"`
	Receipts   bool `koanf:"receipts"`
	URLGrabber bool `koanf:"url_grabber"`
}

// Paths are directories for files NuriMat writes. Empty URLGrabber uses
// $HOME/NuriNet/NuriMat. An empty Messages path uses the URL grabber path.
// Empty State and Cache keep the XDG directories.
type Paths struct {
	URLGrabber string `koanf:"url_grabber"`
	Messages   string `koanf:"messages"`
	State      string `koanf:"state"`
	Cache      string `koanf:"cache"`
}

// MCP is the stdio server switch. It is off unless enabled is true.
type MCP struct {
	Enabled bool `koanf:"enabled"`
}

// Default returns phase 0 defaults.
func Default() Config {
	return Config{
		UI: UIConfig{
			Theme:           "monokai-neon",
			RoomListWidth:   30,
			MemberListWidth: 24,
			ShowRoomList:    true,
			ShowMembers:     true,
			MessageStyle:    true,
		},
		Keybindings: Keybindings{
			CommandPalette: "ctrl+p",
			QuickSwitcher:  "ctrl+k",
			ToggleRoomList: "ctrl+b",
			ToggleMembers:  "ctrl+shift+b",
			NextRoom:       "ctrl+n",
			PrevMessage:    "ctrl+[",
			NextMessage:    "ctrl+]",
			Reply:          "ctrl+r",
			React:          "ctrl+y",
			Redact:         "ctrl+x",
			Edit:           "ctrl+e",
		},
		Account: Account{DeviceName: "nurimat"},
		Features: Features{
			Encryption: true,
			Typing:     true,
			Receipts:   true,
		},
	}
}

// XDGConfigHome returns $XDG_CONFIG_HOME or ~/.config.
func XDGConfigHome() string {
	if v := os.Getenv("XDG_CONFIG_HOME"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".config"
	}
	return filepath.Join(home, ".config")
}

// XDGStateHome returns $XDG_STATE_HOME or ~/.local/state.
func XDGStateHome() string {
	if v := os.Getenv("XDG_STATE_HOME"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".local/state"
	}
	return filepath.Join(home, ".local", "state")
}

// XDGCacheHome returns $XDG_CACHE_HOME or ~/.cache.
func XDGCacheHome() string {
	if v := os.Getenv("XDG_CACHE_HOME"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".cache"
	}
	return filepath.Join(home, ".cache")
}

// AppConfigDir is ~/.config/nurimat.
func AppConfigDir() string { return filepath.Join(XDGConfigHome(), "nurimat") }

// SharedConfigDir is ~/.config/nuri.
func SharedConfigDir() string { return filepath.Join(XDGConfigHome(), "nuri") }

// AppStateDir is ~/.local/state/nurimat.
func AppStateDir() string { return filepath.Join(XDGStateHome(), "nurimat") }

// AppCacheDir is ~/.cache/nurimat.
func AppCacheDir() string { return filepath.Join(XDGCacheHome(), "nurimat") }

// Load reads ~/.config/nurimat/config.toml. A missing file yields defaults.
func Load() (Config, error) {
	return LoadFile("")
}

// LoadFile reads path. An empty path is ~/.config/nurimat/config.toml.
// A missing file yields defaults. The directory of path is the app config
// directory, so themes beside that file are found. Shared themes under
// ~/.config/nuri/themes/ still load.
func LoadFile(path string) (Config, error) {
	cfg := Default()
	cfg.SharedDir = SharedConfigDir()
	cfg.Path = path
	if strings.TrimSpace(path) == "" {
		cfg.ConfigDir = AppConfigDir()
		cfg.Path = filepath.Join(cfg.ConfigDir, "config.toml")
	} else {
		cfg.ConfigDir = filepath.Dir(path)
	}
	if _, err := os.Stat(cfg.Path); err == nil {
		k := koanf.New(".")
		if err := k.Load(file.Provider(cfg.Path), toml.Parser()); err != nil {
			return cfg, fmt.Errorf("load config %s: %w", cfg.Path, err)
		}
		if err := k.Unmarshal("", &cfg); err != nil {
			return cfg, fmt.Errorf("unmarshal config: %w", err)
		}
	}
	cfg.applyDefaults()
	cfg.SharedDir = SharedConfigDir()
	if strings.TrimSpace(path) == "" {
		cfg.ConfigDir = AppConfigDir()
		cfg.Path = filepath.Join(cfg.ConfigDir, "config.toml")
	} else {
		cfg.Path = path
		cfg.ConfigDir = filepath.Dir(path)
	}
	return cfg, nil
}

// StateDir is the directory for the database, the log, and crypto.db.
func (c Config) StateDir() (string, error) {
	if strings.TrimSpace(c.Paths.State) == "" {
		return AppStateDir(), nil
	}
	return ExpandPath(c.Paths.State)
}

// CacheDir is the directory for downloaded media.
func (c Config) CacheDir() (string, error) {
	if strings.TrimSpace(c.Paths.Cache) == "" {
		return AppCacheDir(), nil
	}
	return ExpandPath(c.Paths.Cache)
}

// ExpandPath resolves ~ and a relative path against the home directory.
func ExpandPath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", nil
	}
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if path == "~" {
			return home, nil
		}
		return filepath.Clean(filepath.Join(home, path[2:])), nil
	}
	if filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Clean(filepath.Join(home, path)), nil
}

func (c *Config) applyDefaults() {
	if c.UI.Theme == "" {
		c.UI.Theme = "monokai-neon"
	}
	if c.UI.RoomListWidth <= 0 {
		c.UI.RoomListWidth = 30
	}
	if c.UI.MemberListWidth <= 0 {
		c.UI.MemberListWidth = 24
	}
	if c.Keybindings.CommandPalette == "" {
		c.Keybindings.CommandPalette = "ctrl+p"
	}
	if c.Keybindings.QuickSwitcher == "" {
		c.Keybindings.QuickSwitcher = "ctrl+k"
	}
	if c.Keybindings.ToggleRoomList == "" {
		c.Keybindings.ToggleRoomList = "ctrl+b"
	}
	if c.Keybindings.ToggleMembers == "" {
		c.Keybindings.ToggleMembers = "ctrl+shift+b"
	}
	if c.Keybindings.NextRoom == "" {
		c.Keybindings.NextRoom = "ctrl+n"
	}
	if c.Keybindings.PrevMessage == "" {
		c.Keybindings.PrevMessage = "ctrl+["
	}
	if c.Keybindings.NextMessage == "" {
		c.Keybindings.NextMessage = "ctrl+]"
	}
	if c.Keybindings.Reply == "" {
		c.Keybindings.Reply = "ctrl+r"
	}
	if c.Keybindings.React == "" {
		c.Keybindings.React = "ctrl+y"
	}
	if c.Keybindings.Redact == "" {
		c.Keybindings.Redact = "ctrl+x"
	}
	if c.Keybindings.Edit == "" {
		c.Keybindings.Edit = "ctrl+e"
	}
	if c.Account.DeviceName == "" {
		c.Account.DeviceName = "nurimat"
	}
}

// UseCommandIDs records the palette ids this config can bind. A missing entry
// is stored as an empty chord. The list is not read from the TOML file.
func (c *Config) UseCommandIDs(ids []string) {
	c.CommandIDs = append([]string(nil), ids...)
	if c.Keybindings.Commands == nil {
		c.Keybindings.Commands = map[string]string{}
	}
	for _, id := range c.CommandIDs {
		if _, ok := c.Keybindings.Commands[id]; !ok {
			c.Keybindings.Commands[id] = ""
		}
	}
}

// Save writes the known fields to config.toml. It never writes a password.
func (c Config) Save() error {
	if c.Path == "" {
		return fmt.Errorf("config path is empty")
	}
	if err := os.MkdirAll(filepath.Dir(c.Path), 0o755); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("# NuriMat configuration. The password is never stored here.\n\n")
	fmt.Fprintf(&b, "[ui]\ntheme = %q\nroom_list_width = %d\nmember_list_width = %d\nshow_room_list = %t\nshow_members = %t\nmessage_style = %t\n\n",
		c.UI.Theme, c.UI.RoomListWidth, c.UI.MemberListWidth, c.UI.ShowRoomList, c.UI.ShowMembers, c.UI.MessageStyle)
	fmt.Fprintf(&b, "[keybindings]\ncommand_palette = %q\nquick_switcher = %q\ntoggle_room_list = %q\ntoggle_members = %q\nnext_room = %q\nprev_message = %q\nnext_message = %q\nreply = %q\nreact = %q\nredact = %q\nedit = %q\n\n",
		c.Keybindings.CommandPalette, c.Keybindings.QuickSwitcher, c.Keybindings.ToggleRoomList, c.Keybindings.ToggleMembers, c.Keybindings.NextRoom,
		c.Keybindings.PrevMessage, c.Keybindings.NextMessage, c.Keybindings.Reply, c.Keybindings.React, c.Keybindings.Redact, c.Keybindings.Edit)
	b.WriteString("[keybindings.commands]\n")
	commands := c.Keybindings.Commands
	for _, id := range c.commandIDsToSave() {
		fmt.Fprintf(&b, "%q = %q\n", id, commands[id])
	}
	b.WriteByte('\n')
	fmt.Fprintf(&b, "[account]\nhomeserver = %q\nuser_id = %q\ndevice_name = %q\n\n",
		c.Account.Homeserver, c.Account.UserID, c.Account.DeviceName)
	fmt.Fprintf(&b, "[features]\nencryption = %t\ntyping = %t\nreceipts = %t\nurl_grabber = %t\n\n",
		c.Features.Encryption, c.Features.Typing, c.Features.Receipts, c.Features.URLGrabber)
	fmt.Fprintf(&b, "[paths]\nurl_grabber = %q\nmessages = %q\nstate = %q\ncache = %q\n\n",
		c.Paths.URLGrabber, c.Paths.Messages, c.Paths.State, c.Paths.Cache)
	fmt.Fprintf(&b, "[mcp]\nenabled = %t\n", c.MCP.Enabled)
	return os.WriteFile(c.Path, []byte(b.String()), 0o644)
}

func (c Config) commandIDsToSave() []string {
	seen := map[string]bool{}
	ids := make([]string, 0, len(c.CommandIDs)+len(c.Keybindings.Commands))
	for _, id := range c.CommandIDs {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	var extra []string
	for id := range c.Keybindings.Commands {
		if id == "" || seen[id] {
			continue
		}
		extra = append(extra, id)
	}
	sort.Strings(extra)
	return append(ids, extra...)
}

// ThemeSearchPaths returns directories searched for theme files.
func (c Config) ThemeSearchPaths(builtin string) []string {
	return []string{
		filepath.Join(c.ConfigDir, "themes"),
		filepath.Join(c.SharedDir, "themes"),
		builtin,
	}
}
