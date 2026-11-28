// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"sort"
	"strings"

	"github.com/IMetZach/NuriMat/internal/storage"
)

// Sidebar is the left column: direct messages and multi-user chats, then one tree per space.
type Sidebar struct {
	DMs    []storage.Room
	Groups []storage.Room
	Spaces []SpaceNode
}

// SpaceNode is a joined space or a room inside one. Children are joined channels and subspaces.
type SpaceNode struct {
	Room     storage.Room
	Children []SpaceNode
}

// LineKind distinguishes headers, gaps, and selectable rooms.
type LineKind int

const (
	// LineHeader is a band title. It is not a room.
	LineHeader LineKind = iota
	// LineGap is a blank separator.
	LineGap
	// LineDim is an empty-band placeholder.
	LineDim
	// LineRoom is a direct message, group chat, or channel.
	LineRoom
	// LineSpace is a joined space, drawn as a tree root or a nested subspace.
	LineSpace
)

// Line is one row of the left sidebar.
type Line struct {
	Kind    LineKind
	RoomID  string
	Text    string
	CanFold bool
}

// Selectable reports whether j and k land on this row.
func (l Line) Selectable() bool {
	return l.Kind == LineRoom || l.Kind == LineSpace
}

// BuildSidebar groups direct messages and multi-user chats at the top.
// A joined space becomes its own tree. Rooms listed in a joined space are
// omitted from the group-chat band. Direct messages stay in the top band.
func BuildSidebar(rooms []storage.Room, edges []storage.SpaceChild) Sidebar {
	byID := make(map[string]storage.Room, len(rooms))
	for _, room := range rooms {
		byID[room.ID] = room
	}
	childrenOf := map[string][]storage.SpaceChild{}
	for _, edge := range edges {
		parent, ok := byID[edge.SpaceID]
		if !ok || !parent.Space {
			continue
		}
		child, ok := byID[edge.ChildID]
		if !ok || child.Direct {
			continue
		}
		childrenOf[edge.SpaceID] = append(childrenOf[edge.SpaceID], edge)
	}
	for id, list := range childrenOf {
		sort.SliceStable(list, func(i, j int) bool {
			return childLess(list[i], list[j])
		})
		childrenOf[id] = list
	}

	inSpace := map[string]bool{}
	for id := range childrenOf {
		for _, edge := range childrenOf[id] {
			inSpace[edge.ChildID] = true
		}
	}

	var sidebar Sidebar
	var spaces []storage.Room
	for _, room := range rooms {
		switch {
		case room.Direct:
			sidebar.DMs = append(sidebar.DMs, room)
		case room.Space && !inSpace[room.ID]:
			spaces = append(spaces, room)
		case !room.Space && !inSpace[room.ID]:
			sidebar.Groups = append(sidebar.Groups, room)
		}
	}
	sortBand(sidebar.DMs)
	sortBand(sidebar.Groups)
	sort.SliceStable(spaces, func(i, j int) bool {
		return strings.ToLower(RoomLabel(spaces[i])) < strings.ToLower(RoomLabel(spaces[j]))
	})
	for _, space := range spaces {
		sidebar.Spaces = append(sidebar.Spaces, spaceNode(space.ID, byID, childrenOf, map[string]bool{}))
	}
	return sidebar
}

func childLess(a, b storage.SpaceChild) bool {
	switch {
	case a.Order != "" && b.Order == "":
		return true
	case a.Order == "" && b.Order != "":
		return false
	case a.Order != b.Order:
		return a.Order < b.Order
	case a.OriginTS != b.OriginTS:
		return a.OriginTS < b.OriginTS
	default:
		return a.ChildID < b.ChildID
	}
}

func spaceNode(id string, byID map[string]storage.Room, childrenOf map[string][]storage.SpaceChild, stack map[string]bool) SpaceNode {
	room := byID[id]
	node := SpaceNode{Room: room}
	if stack[id] {
		return node
	}
	stack[id] = true
	for _, edge := range childrenOf[id] {
		child := byID[edge.ChildID]
		if child.Space {
			node.Children = append(node.Children, spaceNode(child.ID, byID, childrenOf, stack))
			continue
		}
		node.Children = append(node.Children, SpaceNode{Room: child})
	}
	delete(stack, id)
	return node
}

// Lines renders the sidebar top to bottom. folded room ids hide that space's children.
func (s Sidebar) Lines(folded map[string]bool) []Line {
	lines := []Line{{Kind: LineHeader, Text: "Direct messages"}}
	if len(s.DMs) == 0 {
		lines = append(lines, Line{Kind: LineDim, Text: "  —"})
	}
	for _, room := range s.DMs {
		lines = append(lines, Line{Kind: LineRoom, RoomID: room.ID, Text: "  " + DisplayLabel(room)})
	}
	lines = append(lines, Line{Kind: LineGap})
	lines = append(lines, Line{Kind: LineHeader, Text: "Group Chats"})
	if len(s.Groups) == 0 {
		lines = append(lines, Line{Kind: LineDim, Text: "  —"})
	}
	for _, room := range s.Groups {
		lines = append(lines, Line{Kind: LineRoom, RoomID: room.ID, Text: "  " + DisplayLabel(room)})
	}
	for _, space := range s.Spaces {
		lines = append(lines, Line{Kind: LineGap})
		lines = appendNode(lines, space, nil, false, true, folded)
	}
	return lines
}

func appendNode(lines []Line, node SpaceNode, ancestors []bool, last, root bool, folded map[string]bool) []Line {
	var b strings.Builder
	if !root {
		for _, cont := range ancestors {
			if cont {
				b.WriteString("│ ")
			} else {
				b.WriteString("  ")
			}
		}
		if last {
			b.WriteString("└ ")
		} else {
			b.WriteString("├ ")
		}
	}
	canFold := node.Room.Space && len(node.Children) > 0
	collapsed := canFold && folded[node.Room.ID]
	if canFold {
		if collapsed {
			b.WriteString("▶ ")
		} else {
			b.WriteString("▼ ")
		}
	}
	b.WriteString(DisplayLabel(node.Room))
	kind := LineRoom
	if node.Room.Space {
		kind = LineSpace
	}
	lines = append(lines, Line{Kind: kind, RoomID: node.Room.ID, Text: b.String(), CanFold: canFold})
	if collapsed {
		return lines
	}
	next := ancestors
	if !root {
		next = append(append([]bool{}, ancestors...), !last)
	}
	for i, child := range node.Children {
		lines = appendNode(lines, child, next, i == len(node.Children)-1, false, folded)
	}
	return lines
}

// SpaceChildren returns the stored space tree edges.
func (c *Client) SpaceChildren() ([]storage.SpaceChild, error) {
	return c.db.ListSpaceChildren()
}
