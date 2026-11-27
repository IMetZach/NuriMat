// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/net/html"
)

// StyledBody renders formatted_body when it is HTML, and falls back to plain text.
func StyledBody(body, formatted string) string {
	if strings.TrimSpace(formatted) == "" {
		return body
	}
	rendered := InlineHTML(formatted)
	if strings.TrimSpace(rendered) == "" {
		return body
	}
	return rendered
}

// InlineHTML keeps bold, italic, code, and quote from a small HTML subset.
// Other tags are dropped. An mx-reply block is omitted.
func InlineHTML(formatted string) string {
	z := html.NewTokenizer(strings.NewReader(formatted))
	var b strings.Builder
	var bold, italic, code, quote int
	skip := 0
	for {
		switch z.Next() {
		case html.ErrorToken:
			return b.String()
		case html.StartTagToken:
			name, _ := z.TagName()
			switch string(name) {
			case "mx-reply":
				skip++
			case "b", "strong":
				bold++
			case "i", "em":
				italic++
			case "code", "pre":
				code++
			case "blockquote":
				quote++
			case "br", "p":
				if skip == 0 && b.Len() > 0 {
					b.WriteByte(' ')
				}
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			switch string(name) {
			case "mx-reply":
				if skip > 0 {
					skip--
				}
			case "b", "strong":
				if bold > 0 {
					bold--
				}
			case "i", "em":
				if italic > 0 {
					italic--
				}
			case "code", "pre":
				if code > 0 {
					code--
				}
			case "blockquote":
				if quote > 0 {
					quote--
				}
			}
		case html.TextToken:
			if skip > 0 {
				continue
			}
			text := string(z.Text())
			if text == "" {
				continue
			}
			if code > 0 {
				text = "`" + text + "`"
			}
			if quote > 0 {
				text = "│ " + text
			}
			style := lipgloss.NewStyle()
			if bold > 0 {
				style = style.Bold(true)
			}
			if italic > 0 {
				style = style.Italic(true)
			}
			if bold > 0 || italic > 0 {
				text = style.Render(text)
			}
			b.WriteString(text)
		}
	}
}
