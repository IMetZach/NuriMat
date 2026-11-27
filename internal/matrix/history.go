// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

// VisibleAt reports whether an event at eventTS may be shown for this history visibility.
// joinedTS and invitedTS are the local user's membership timestamps. Zero means unknown.
func VisibleAt(visibility string, eventTS, joinedTS, invitedTS int64) bool {
	switch visibility {
	case "joined":
		return joinedTS > 0 && eventTS >= joinedTS
	case "invited":
		bound := invitedTS
		if bound == 0 {
			bound = joinedTS
		}
		return bound > 0 && eventTS >= bound
	default:
		return true
	}
}
