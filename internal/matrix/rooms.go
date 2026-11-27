// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"sort"
	"strings"

	"github.com/sahilm/fuzzy"

	"gitlab.com/nurinet/nurimat/internal/storage"
)

// DirectSet flattens an m.direct map into a set of room ids.
func DirectSet(direct map[string][]string) map[string]struct{} {
	set := make(map[string]struct{})
	for _, rooms := range direct {
		for _, id := range rooms {
			if id != "" {
				set[id] = struct{}{}
			}
		}
	}
	return set
}

// AssignBands marks rooms listed in direct as direct messages and sorts both bands
// by most recent activity. Rooms absent from the map stay group chats.
func AssignBands(rooms []storage.Room, direct map[string][]string) (dms, groups []storage.Room) {
	set := DirectSet(direct)
	marked := make([]storage.Room, len(rooms))
	for i, room := range rooms {
		_, room.Direct = set[room.ID]
		marked[i] = room
	}
	return SplitBands(marked)
}

// SplitBands separates rooms by the stored direct flag and sorts each band,
// newest activity first.
func SplitBands(rooms []storage.Room) (dms, groups []storage.Room) {
	for _, room := range rooms {
		if room.Direct {
			dms = append(dms, room)
		} else {
			groups = append(groups, room)
		}
	}
	sortBand(dms)
	sortBand(groups)
	return dms, groups
}

// ByRecency returns a copy of rooms, newest activity first.
func ByRecency(rooms []storage.Room) []storage.Room {
	out := append([]storage.Room(nil), rooms...)
	sortBand(out)
	return out
}

func sortBand(rooms []storage.Room) {
	sort.SliceStable(rooms, func(i, j int) bool {
		if rooms[i].LastActivity == rooms[j].LastActivity {
			return rooms[i].Name < rooms[j].Name
		}
		return rooms[i].LastActivity > rooms[j].LastActivity
	})
}

// FilterRooms fuzzy-filters on display name and room id. An empty query keeps recency order.
func FilterRooms(rooms []storage.Room, query string) []storage.Room {
	ordered := ByRecency(rooms)
	query = strings.TrimSpace(query)
	if query == "" {
		return ordered
	}
	targets := make([]string, len(ordered))
	for i, room := range ordered {
		targets[i] = room.Name + " " + room.ID
	}
	matches := fuzzy.Find(query, targets)
	out := make([]storage.Room, 0, len(matches))
	for _, match := range matches {
		out = append(out, ordered[match.Index])
	}
	return out
}

// SenderLabel prefers a member display name, then the localpart of the user id.
func SenderLabel(displayName, userID string) string {
	if name := strings.TrimSpace(displayName); name != "" {
		return name
	}
	return Localpart(userID)
}

// Localpart returns the localpart of a Matrix user id.
func Localpart(userID string) string {
	s := strings.TrimPrefix(userID, "@")
	if i := strings.IndexByte(s, ':'); i >= 0 {
		s = s[:i]
	}
	if s == "" {
		return userID
	}
	return s
}

// RoomLabel is the name shown in the sidebar.
func RoomLabel(room storage.Room) string {
	if strings.TrimSpace(room.Name) != "" {
		return room.Name
	}
	return room.ID
}
