// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Styles are the lipgloss styles for one theme.
type Styles struct {
	Header      lipgloss.Style
	Selected    lipgloss.Style
	Dim         lipgloss.Style
	Title       lipgloss.Style
	Status      lipgloss.Style
	Overlay     lipgloss.Style
	OverlayOn   lipgloss.Style
	Mention     lipgloss.Style
	Room        lipgloss.Style
	EncryptMark lipgloss.Style
	FavMark     lipgloss.Style
}

// Diamond is the sidebar mark for an encrypted room and a favourite.
const Diamond = "◆"

// NewStyles builds styles from a theme.
func NewStyles(t Theme) Styles {
	return Styles{
		Header: lipgloss.NewStyle().Foreground(t.Cyan).Background(t.Background).Bold(true),
		Selected: lipgloss.NewStyle().
			Foreground(t.RosterActive).
			Background(t.Selection),
		Dim:   lipgloss.NewStyle().Foreground(t.Comment).Background(t.Background),
		Title: lipgloss.NewStyle().Foreground(t.Yellow).Background(t.Background).Bold(true),
		Status: lipgloss.NewStyle().
			Foreground(t.StatusFG).
			Background(t.StatusBG),
		Overlay: lipgloss.NewStyle().
			Foreground(t.Foreground).
			Background(t.PaletteBG).
			Border(lipgloss.NormalBorder()).
			BorderForeground(t.Border).
			Padding(0, 1),
		OverlayOn: lipgloss.NewStyle().
			Foreground(t.Background).
			Background(t.PaletteSelected),
		Mention:     lipgloss.NewStyle().Foreground(t.Magenta).Background(t.Background).Bold(true),
		Room:        lipgloss.NewStyle().Foreground(t.Foreground).Background(t.Background),
		EncryptMark: lipgloss.NewStyle().Foreground(t.Cyan).Background(t.Background),
		FavMark:     lipgloss.NewStyle().Foreground(t.Yellow).Background(t.Background),
	}
}

// Fit pads or clips s to width, counting visible cells.
func Fit(s string, width int) string {
	if width <= 0 {
		return ""
	}
	s = strings.ReplaceAll(s, "\n", " ")
	w := lipgloss.Width(s)
	if w <= width {
		return s + strings.Repeat(" ", width-w)
	}
	r := []rune(s)
	for len(r) > 0 && lipgloss.Width(string(r)) > width {
		r = r[:len(r)-1]
	}
	return string(r)
}

// Pane draws a bordered column. width and height are the outer size.
func Pane(content string, width, height int, border, bg, fg lipgloss.Color) string {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	if width < 3 || height < 3 {
		return lipgloss.NewStyle().Width(width).Height(height).Background(bg).Foreground(fg).Render(content)
	}
	innerW := width - 2
	innerH := height - 2
	return lipgloss.NewStyle().
		Width(innerW).
		Height(innerH).
		Border(lipgloss.NormalBorder()).
		BorderForeground(border).
		Background(bg).
		Foreground(fg).
		Render(content)
}

// Lines joins exactly height lines, each fitted to width.
func Lines(rows []string, width, height int) string {
	if height < 1 {
		return ""
	}
	out := make([]string, height)
	for i := 0; i < height; i++ {
		if i < len(rows) {
			out[i] = Fit(rows[i], width)
		} else {
			out[i] = strings.Repeat(" ", width)
		}
	}
	return strings.Join(out, "\n")
}
