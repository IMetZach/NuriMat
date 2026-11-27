// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"gitlab.com/nurinet/nurimat/internal/app"
	"gitlab.com/nurinet/nurimat/internal/command"
	"gitlab.com/nurinet/nurimat/internal/config"
	"gitlab.com/nurinet/nurimat/internal/matrix"
	"gitlab.com/nurinet/nurimat/internal/storage"
	"gitlab.com/nurinet/nurimat/internal/ui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "nurimat: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	if err := storage.EnsureDirs(); err != nil {
		return fmt.Errorf("storage: %w", err)
	}
	logFile, logger, err := setupLogger()
	if err != nil {
		return err
	}
	if logFile != nil {
		defer logFile.Close()
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	cfg.UseCommandIDs(command.IDs)
	theme, err := ui.LoadTheme(cfg.UI.Theme, cfg.ThemeSearchPaths(app.BuiltinThemesDir()))
	if err != nil && logger != nil {
		logger.Warn("theme", "err", err)
	}

	db, err := storage.Open(storage.DBPath())
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer db.Close()

	client := matrix.New(db, logger, cfg.Account.DeviceName)
	client.UseEncryption(cfg.Features.Encryption)
	client.UseURLGrabber(cfg.Features.URLGrabber)
	grabDir, err := matrix.ResolveDir(cfg.Paths.URLGrabber)
	if err != nil {
		return fmt.Errorf("url grabber path: %w", err)
	}
	messageDir := grabDir
	if strings.TrimSpace(cfg.Paths.Messages) != "" {
		messageDir, err = matrix.ResolveDir(cfg.Paths.Messages)
		if err != nil {
			return fmt.Errorf("message path: %w", err)
		}
	}
	client.UseSaveDirs(grabDir, messageDir)
	defer client.Stop()

	p := tea.NewProgram(app.New(cfg, theme, client, logger), tea.WithAltScreen())
	_, err = p.Run()
	return err
}

func setupLogger() (*os.File, *slog.Logger, error) {
	path := storage.LogPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, nil, err
	}
	logger := slog.New(slog.NewTextHandler(io.MultiWriter(f), &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)
	return f, logger, nil
}
