// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"strings"
	"testing"
)

func TestSSOURL(t *testing.T) {
	got := SSOURL("https://matrix.example.org/", "http://127.0.0.1:9/callback")
	if !strings.Contains(got, "https://matrix.example.org/_matrix/client/v3/login/sso/redirect?redirectUrl=") {
		t.Fatal(got)
	}
	if !strings.Contains(got, "127.0.0.1") {
		t.Fatal(got)
	}
}
