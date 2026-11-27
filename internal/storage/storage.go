// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package storage

import (
	"os"
	"path/filepath"

	"gitlab.com/nurinet/nurimat/internal/config"
)

// EnsureDirs creates the XDG cache and state directories for nurimat.
func EnsureDirs() error {
	for _, dir := range []string{config.AppCacheDir(), config.AppStateDir(), config.AppConfigDir()} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}

// LogPath is the slog file under the state directory.
func LogPath() string {
	return filepath.Join(config.AppStateDir(), "nurimat.log")
}

// DBPath is the SQLite file under the state directory.
func DBPath() string {
	return filepath.Join(config.AppStateDir(), "nurimat.db")
}
