// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package config

// CommandIDs are the palette commands that can be bound under [keybindings.commands].
// Commands that already have a top-level chord are still listed. Their entry stays empty
// unless someone sets one. applyDefaults does not invent a chord for an empty entry.
var CommandIDs = []string{
	"login",
	"join",
	"toggle-left",
	"toggle-right",
	"quit",
	"leave",
	"forget",
	"invite",
	"kick",
	"ban",
	"knock",
	"create",
	"direct",
	"redact",
	"history",
	"presence-online",
	"presence-unavailable",
	"presence-offline",
	"reply",
	"edit",
	"react",
	"thread",
	"close-thread",
	"upload",
	"download",
	"save-message",
	"setup-recovery",
	"unlock-recovery",
	"hide-recovery",
	"verify",
	"accept-verification",
	"sas-match",
	"sas-differ",
	"ignore",
	"unignore",
	"favourite",
	"low-priority",
	"clear-tag",
	"search",
	"devices",
	"rename-device",
	"delete-device",
	"sso",
	"mutual",
	"report",
	"url-grabber",
	"about",
}

func (c *Config) ensureCommands() {
	if c.Keybindings.Commands == nil {
		c.Keybindings.Commands = map[string]string{}
	}
	for _, id := range CommandIDs {
		if _, ok := c.Keybindings.Commands[id]; !ok {
			c.Keybindings.Commands[id] = ""
		}
	}
}
