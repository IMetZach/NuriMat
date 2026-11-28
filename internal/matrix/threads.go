// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import "github.com/IMetZach/NuriMat/internal/storage"

// OnMainTimeline reports whether a message is shown in the room buffer.
// Thread replies stay in the thread sub-buffer.
func OnMainTimeline(msg storage.Message) bool {
	return msg.ThreadRoot == ""
}

// InThread reports whether a message belongs in the sub-buffer for root.
func InThread(msg storage.Message, root string) bool {
	if root == "" {
		return false
	}
	return msg.EventID == root || msg.ThreadRoot == root
}
