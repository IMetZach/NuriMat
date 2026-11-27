// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"strings"
	"unicode"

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
// Other tags are dropped. An mx-reply block is omitted. A preformatted block
// keeps its newlines instead of becoming inline code.
func InlineHTML(formatted string) string {
	var b strings.Builder
	for _, block := range parseHTML(formatted) {
		b.WriteString(block.Text)
	}
	return b.String()
}

// Block is one run of a message. Code is true for a fenced or preformatted block.
type Block struct {
	Code bool
	Lang string
	Text string
}

// Blocks splits a message into prose and code. HTML from formatted_body wins.
// A plain body is scanned for fenced code blocks.
func Blocks(body, formatted string) []Block {
	if strings.TrimSpace(formatted) != "" {
		parts := parseHTML(formatted)
		if strings.TrimSpace(joinBlocks(parts)) != "" {
			return parts
		}
	}
	return fenceBlocks(body)
}

func joinBlocks(parts []Block) string {
	var b strings.Builder
	for _, part := range parts {
		b.WriteString(part.Text)
	}
	return b.String()
}

func parseHTML(formatted string) []Block {
	z := html.NewTokenizer(strings.NewReader(formatted))
	var parts []Block
	var prose strings.Builder
	var code strings.Builder
	var bold, italic, inline, quote int
	var inPre bool
	var preLang string
	skip := 0
	flushProse := func() {
		if prose.Len() == 0 {
			return
		}
		parts = append(parts, Block{Text: prose.String()})
		prose.Reset()
	}
	writeProse := func(text string) {
		if text == "" {
			return
		}
		if inline > 0 {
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
		prose.WriteString(text)
	}
	for {
		switch z.Next() {
		case html.ErrorToken:
			if inPre {
				parts = append(parts, Block{Code: true, Lang: preLang, Text: trimCode(code.String())})
			}
			flushProse()
			return parts
		case html.StartTagToken:
			name, class, dataLang := tokenTag(z)
			switch name {
			case "mx-reply":
				skip++
			case "b", "strong":
				bold++
			case "i", "em":
				italic++
			case "pre":
				if !inPre {
					flushProse()
					inPre = true
					preLang = langOf(class, dataLang)
					code.Reset()
				}
			case "code":
				if inPre {
					if preLang == "" {
						preLang = langOf(class, dataLang)
					}
				} else {
					inline++
				}
			case "blockquote":
				quote++
			case "br":
				if skip > 0 {
					break
				}
				if inPre {
					code.WriteByte('\n')
				} else if prose.Len() > 0 {
					prose.WriteByte(' ')
				}
			case "p":
				if skip > 0 || inPre {
					break
				}
				if prose.Len() > 0 {
					prose.WriteByte(' ')
				}
			}
		case html.EndTagToken:
			name, _, _ := tokenTag(z)
			switch name {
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
			case "pre":
				if inPre {
					parts = append(parts, Block{Code: true, Lang: preLang, Text: trimCode(code.String())})
					inPre = false
					preLang = ""
					code.Reset()
				}
			case "code":
				if !inPre && inline > 0 {
					inline--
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
			if inPre {
				code.WriteString(text)
				continue
			}
			writeProse(text)
		}
	}
}

func tokenTag(z *html.Tokenizer) (name, class, dataLang string) {
	raw, has := z.TagName()
	name = string(raw)
	if !has {
		return name, "", ""
	}
	for {
		key, val, more := z.TagAttr()
		switch string(key) {
		case "class":
			class = string(val)
		case "data-language":
			dataLang = string(val)
		}
		if !more {
			break
		}
	}
	return name, class, dataLang
}

func langOf(class, dataLang string) string {
	if lang := cleanLang(dataLang); lang != "" {
		return lang
	}
	return langFromClass(class)
}

func langFromClass(class string) string {
	for _, field := range strings.Fields(class) {
		for _, prefix := range []string{"language-", "lang-"} {
			if strings.HasPrefix(field, prefix) {
				return cleanLang(strings.TrimPrefix(field, prefix))
			}
		}
	}
	return ""
}

func cleanLang(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		s = s[:i]
	}
	var b strings.Builder
	for _, r := range s {
		if r > unicode.MaxASCII {
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("+#.-_", r) {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if runes := []rune(out); len(runes) > 16 {
		out = string(runes[:16])
	}
	return out
}

func trimCode(s string) string {
	return strings.Trim(s, "\n")
}
