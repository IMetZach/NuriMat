// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import "strings"

// Quote prefixes a reply with a one-line quote of its parent.
func Quote(parentLabel, parentBody, body string) string {
	lead := QuoteLead(parentLabel, parentBody)
	if lead == "↩" {
		return "↩ " + body
	}
	return lead + " " + body
}

// QuoteLead is the reply quote without the reply body.
func QuoteLead(parentLabel, parentBody string) string {
	snippet := oneLine(parentBody, 40)
	switch {
	case parentLabel == "" && snippet == "":
		return "↩"
	case parentLabel == "":
		return "↩ " + snippet + " —"
	case snippet == "":
		return "↩ " + parentLabel + " —"
	default:
		return "↩ " + parentLabel + ": " + snippet + " —"
	}
}

func oneLine(text string, max int) string {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\n", " "))
	if max > 0 && len([]rune(text)) > max {
		return string([]rune(text)[:max]) + "…"
	}
	return text
}
