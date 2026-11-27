// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
)

// Layout turns one message into rows that fit width. A code block is a frame.
// The language sits on the top edge when the message names one.
func Layout(head, body, formatted string, width int) []string {
	if width < 1 {
		width = 1
	}
	var rows []string
	line := head
	for _, block := range Blocks(body, formatted) {
		if block.Code {
			if line != "" {
				rows = append(rows, line)
				line = ""
			}
			rows = append(rows, frameCode(block.Lang, block.Text, width)...)
			continue
		}
		for _, part := range proseLines(block.Text) {
			if line != "" {
				line += " " + part
				rows = append(rows, line)
				line = ""
				continue
			}
			rows = append(rows, part)
		}
	}
	if line != "" {
		rows = append(rows, line)
	}
	if len(rows) == 0 {
		return []string{head}
	}
	return rows
}

func proseLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if !strings.Contains(text, "\n") {
		text = strings.TrimSpace(text)
		if text == "" {
			return nil
		}
		return []string{text}
	}
	var out []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		out = append(out, line)
	}
	return out
}

func fenceBlocks(body string) []Block {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	lines := strings.Split(body, "\n")
	var parts []Block
	var prose []string
	flush := func() {
		text := strings.Trim(strings.Join(prose, "\n"), "\n")
		prose = nil
		if strings.TrimSpace(text) == "" {
			return
		}
		parts = append(parts, Block{Text: text})
	}
	for i := 0; i < len(lines); i++ {
		lang, mark, size, ok := openFence(lines[i])
		if !ok {
			prose = append(prose, lines[i])
			continue
		}
		flush()
		var code []string
		i++
		for i < len(lines) && !closeFence(lines[i], mark, size) {
			code = append(code, lines[i])
			i++
		}
		parts = append(parts, Block{Code: true, Lang: lang, Text: strings.Join(code, "\n")})
	}
	flush()
	if len(parts) == 0 {
		return []Block{{Text: body}}
	}
	return parts
}

func openFence(line string) (lang string, mark byte, size int, ok bool) {
	s := strings.TrimRight(line, " \t")
	lead := 0
	for lead < len(s) && lead < 3 && s[lead] == ' ' {
		lead++
	}
	s = s[lead:]
	if len(s) < 3 {
		return "", 0, 0, false
	}
	mark = s[0]
	if mark != '`' && mark != '~' {
		return "", 0, 0, false
	}
	n := 0
	for n < len(s) && s[n] == mark {
		n++
	}
	if n < 3 {
		return "", 0, 0, false
	}
	info := strings.TrimSpace(s[n:])
	if mark == '`' && strings.Contains(info, "`") {
		return "", 0, 0, false
	}
	if i := strings.IndexAny(info, " \t"); i >= 0 {
		info = info[:i]
	}
	return cleanLang(info), mark, n, true
}

func closeFence(line string, mark byte, size int) bool {
	s := strings.TrimSpace(line)
	if len(s) < size {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] != mark {
			return false
		}
	}
	return len(s) >= size
}

func frameCode(lang, source string, width int) []string {
	source = strings.ReplaceAll(source, "\t", "    ")
	source = strings.ReplaceAll(source, "\r\n", "\n")
	codeLines := strings.Split(source, "\n")
	if width < 4 {
		if lang != "" {
			return append([]string{lang}, codeLines...)
		}
		return codeLines
	}
	inner := width - 4
	if inner < 1 {
		inner = 1
	}
	rows := []string{topBorder(lang, width)}
	for _, line := range codeLines {
		for _, part := range wrapCells(line, inner) {
			rows = append(rows, "│ "+padCells(part, inner)+" │")
		}
	}
	rows = append(rows, "└"+strings.Repeat("─", width-2)+"┘")
	return rows
}

func topBorder(lang string, width int) string {
	inner := width - 2
	label := ""
	if lang != "" {
		label = " " + lang + " "
		if lipgloss.Width(label) > inner {
			room := inner - 2
			if room < 1 {
				label = ""
			} else {
				label = " " + truncateCells(lang, room) + " "
			}
		}
		if lipgloss.Width(label) > inner {
			label = ""
		}
	}
	dashes := inner - lipgloss.Width(label)
	if dashes < 0 {
		dashes = 0
	}
	return "┌" + label + strings.Repeat("─", dashes) + "┐"
}

func wrapCells(s string, width int) []string {
	if width < 1 {
		width = 1
	}
	if s == "" {
		return []string{""}
	}
	var lines []string
	var b strings.Builder
	n := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if rw < 1 {
			rw = 1
		}
		if n > 0 && n+rw > width {
			lines = append(lines, b.String())
			b.Reset()
			n = 0
		}
		b.WriteRune(r)
		n += rw
	}
	if b.Len() > 0 {
		lines = append(lines, b.String())
	}
	if len(lines) == 0 {
		return []string{""}
	}
	return lines
}

func padCells(s string, width int) string {
	w := lipgloss.Width(s)
	if w >= width {
		return s
	}
	return s + strings.Repeat(" ", width-w)
}

func truncateCells(s string, width int) string {
	if width < 1 {
		return ""
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		if !unicode.IsPrint(r) {
			continue
		}
		rw := lipgloss.Width(string(r))
		if n+rw > width {
			break
		}
		b.WriteRune(r)
		n += rw
	}
	return b.String()
}
