// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"maunium.net/go/mautrix/event"

	"github.com/IMetZach/NuriMat/internal/storage"
)

func (c *Client) applyPower(ev *event.Event) {
	if err := ev.Content.ParseRaw(ev.Type); err != nil || ev.RoomID == "" {
		return
	}
	pl := ev.Content.AsPowerLevels()
	users := map[string]int{}
	for user, level := range pl.Users {
		users[user.String()] = level
	}
	_ = c.db.SavePower(storage.Power{
		RoomID:        ev.RoomID.String(),
		UsersDefault:  pl.UsersDefault,
		EventsDefault: pl.EventsDefault,
		Invite:        pl.Invite(),
		Kick:          pl.Kick(),
		Ban:           pl.Ban(),
		Redact:        pl.Redact(),
		Users:         users,
	})
}

// UserLevel is the user's power level, or users_default.
func UserLevel(p storage.Power, userID string) int {
	if level, ok := p.Users[userID]; ok {
		return level
	}
	return p.UsersDefault
}

// CanInvite reports whether userID may invite.
func CanInvite(p storage.Power, userID string) bool {
	return UserLevel(p, userID) >= p.Invite
}

// CanKick reports whether actor may kick target.
func CanKick(p storage.Power, actor, target string) bool {
	level := UserLevel(p, actor)
	return level >= p.Kick && level > UserLevel(p, target)
}

// CanBan reports whether actor may ban target.
func CanBan(p storage.Power, actor, target string) bool {
	level := UserLevel(p, actor)
	return level >= p.Ban && level > UserLevel(p, target)
}

// CanRedact reports whether actor may redact an event sent by sender.
func CanRedact(p storage.Power, actor, sender string) bool {
	level := UserLevel(p, actor)
	if level >= p.Redact {
		return true
	}
	return actor == sender && level >= p.EventsDefault
}
