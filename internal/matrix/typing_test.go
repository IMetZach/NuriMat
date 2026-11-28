// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import "testing"

func TestTypingLineAndReceipts(t *testing.T) {
	if TypingLine(nil) != "" || TypingLine([]string{"Ada"}) != "Ada is typing" || TypingLine([]string{"Ada", "Bob"}) != "Ada and Bob are typing" {
		t.Fatal(TypingLine([]string{"Ada", "Bob"}))
	}
	if TypingLine([]string{"Ada", "Bob", "Cam"}) != "Ada, Bob, and others are typing" {
		t.Fatal(TypingLine([]string{"Ada", "Bob", "Cam"}))
	}
	if ReceiptSuffix(nil) != "" || ReceiptSuffix([]string{"Ada"}) != " · read by Ada" {
		t.Fatal(ReceiptSuffix([]string{"Ada"}))
	}
}
