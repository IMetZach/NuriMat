// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import "testing"

func TestQuote(t *testing.T) {
	if got := Quote("Ada", "hello\nthere", "yes"); got != "↩ Ada: hello there — yes" {
		t.Fatal(got)
	}
}
