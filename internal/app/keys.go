// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package app

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// decodeCSIBody maps an xterm modifyOtherKeys body or a kitty CSI-u body to a
// Bubble Tea key name such as "ctrl+shift+b". The body is the sequence after CSI.
func decodeCSIBody(body string) (string, bool) {
	body = strings.TrimSpace(body)
	if body == "" {
		return "", false
	}
	if code, mod, ok := splitKitty(body); ok {
		return modifierChord(code, mod)
	}
	if strings.HasPrefix(body, "27;") && strings.HasSuffix(body, "~") {
		parts := strings.Split(strings.TrimSuffix(body, "~"), ";")
		if len(parts) == 3 {
			mod, err1 := strconv.Atoi(parts[1])
			code, err2 := strconv.Atoi(parts[2])
			if err1 == nil && err2 == nil {
				return modifierChord(code, mod)
			}
		}
	}
	return "", false
}

// chordFromCSIString reads the debug form bubbletea uses for an unknown CSI
// sequence: "?CSI<body>?".
func chordFromCSIString(s string) (string, bool) {
	if !strings.HasPrefix(s, "?CSI") || !strings.HasSuffix(s, "?") {
		return "", false
	}
	body := strings.TrimSuffix(strings.TrimPrefix(s, "?CSI"), "?")
	return decodeCSIBody(body)
}

func splitKitty(body string) (code, mod int, ok bool) {
	if !strings.HasSuffix(body, "u") {
		return 0, 0, false
	}
	parts := strings.Split(strings.TrimSuffix(body, "u"), ";")
	if len(parts) != 2 {
		return 0, 0, false
	}
	code, err1 := strconv.Atoi(parts[0])
	mod, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	return code, mod, true
}

// modifierChord uses the xterm/kitty modifier encoding: 1 + shift + 2*alt + 4*ctrl + 8*super.
func modifierChord(code, mod int) (string, bool) {
	if mod < 2 || code < 1 {
		return "", false
	}
	letter := unicode.ToLower(rune(code))
	if letter < 'a' || letter > 'z' {
		return "", false
	}
	bits := mod - 1
	var b strings.Builder
	if bits&4 != 0 {
		b.WriteString("ctrl+")
	}
	if bits&1 != 0 {
		b.WriteString("shift+")
	}
	if bits&2 != 0 {
		b.WriteString("alt+")
	}
	if bits&8 != 0 {
		b.WriteString("super+")
	}
	if b.Len() == 0 {
		return "", false
	}
	b.WriteRune(letter)
	return b.String(), true
}

func formatKeyLine(key, action string) string {
	return fmt.Sprintf("%-16s %s", key, action)
}
