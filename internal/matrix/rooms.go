// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"sort"
	"strings"

	"github.com/sahilm/fuzzy"

	"github.com/IMetZach/NuriMat/internal/storage"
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
		if ri, rj := tagRank(rooms[i].Tag), tagRank(rooms[j].Tag); ri != rj {
			return ri > rj
		}
		if rooms[i].LastActivity == rooms[j].LastActivity {
			return rooms[i].Name < rooms[j].Name
		}
		return rooms[i].LastActivity > rooms[j].LastActivity
	})
}

func tagRank(tag string) int {
	switch tag {
	case "m.favourite":
		return 2
	case "m.lowpriority":
		return 0
	default:
		return 1
	}
}

// SwitchableRooms drops spaces. The quick switcher lists chats, not the space itself.
func SwitchableRooms(rooms []storage.Room) []storage.Room {
	out := make([]storage.Room, 0, len(rooms))
	for _, room := range rooms {
		if room.Space {
			continue
		}
		out = append(out, room)
	}
	return out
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
	if explicitName(room) {
		return room.Name
	}
	return room.ID
}

// WithDMNames fills a direct chat that has no m.room.name with the other
// member's display name. The stored room id is only a placeholder.
func WithDMNames(rooms []storage.Room, self string, members []storage.Member) []storage.Room {
	best := map[string]int{}
	names := map[string][]string{}
	for _, mem := range members {
		if mem.RoomID == "" || mem.UserID == "" || mem.UserID == self {
			continue
		}
		rank := memberRank(mem.Membership)
		prev, seen := best[mem.RoomID]
		if seen && rank < prev {
			continue
		}
		if seen && rank > prev {
			names[mem.RoomID] = nil
		}
		best[mem.RoomID] = rank
		names[mem.RoomID] = append(names[mem.RoomID], SenderLabel(mem.DisplayName, mem.UserID))
	}
	out := append([]storage.Room(nil), rooms...)
	for i, room := range out {
		if !room.Direct || explicitName(room) {
			continue
		}
		peers := names[room.ID]
		if len(peers) == 0 {
			continue
		}
		sort.Strings(peers)
		out[i].Name = strings.Join(peers, ", ")
	}
	return out
}

func explicitName(room storage.Room) bool {
	name := strings.TrimSpace(room.Name)
	return name != "" && name != room.ID
}

func memberRank(membership string) int {
	switch membership {
	case "join":
		return 3
	case "invite":
		return 2
	case "leave":
		return 1
	default:
		return 0
	}
}
