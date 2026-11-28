// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import "testing"

func TestPresenceMark(t *testing.T) {
	if PresenceMark("online") != "● " || PresenceMark("unavailable") != "○ " || PresenceMark("offline") != "· " {
		t.Fatal(PresenceMark("online"), PresenceMark("unavailable"), PresenceMark("offline"))
	}
}
