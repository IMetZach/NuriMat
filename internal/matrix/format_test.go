// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"strings"
	"testing"
)

func TestInlineHTML(t *testing.T) {
	got := InlineHTML(`<mx-reply><b>old</b></mx-reply><b>yes</b> <i>now</i> <code>x</code> <blockquote>quoted</blockquote>`)
	if strings.Contains(got, "old") || strings.Contains(got, "<b>") || !strings.Contains(got, "yes") || !strings.Contains(got, "`x`") || !strings.Contains(got, "│ quoted") {
		t.Fatal(got)
	}
}
