// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import "strings"

// Quote prefixes a reply with a one-line quote of its parent.
func Quote(parentLabel, parentBody, body string) string {
	snippet := oneLine(parentBody, 40)
	switch {
	case parentLabel == "" && snippet == "":
		return "↩ " + body
	case parentLabel == "":
		return "↩ " + snippet + " — " + body
	case snippet == "":
		return "↩ " + parentLabel + " — " + body
	default:
		return "↩ " + parentLabel + ": " + snippet + " — " + body
	}
}

func oneLine(text string, max int) string {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\n", " "))
	if max > 0 && len([]rune(text)) > max {
		return string([]rune(text)[:max]) + "…"
	}
	return text
}
