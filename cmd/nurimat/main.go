// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"gitlab.com/nurinet/nurimat/internal/app"
	"gitlab.com/nurinet/nurimat/internal/command"
	"gitlab.com/nurinet/nurimat/internal/config"
	"gitlab.com/nurinet/nurimat/internal/matrix"
	"gitlab.com/nurinet/nurimat/internal/mcp"
	"gitlab.com/nurinet/nurimat/internal/storage"
	"gitlab.com/nurinet/nurimat/internal/ui"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}
		fmt.Fprintf(os.Stderr, "nurimat: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	headless, configPath, err := parseArgs(args)
	if err != nil {
		return err
	}
	cfg, err := config.LoadFile(configPath)
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	cfg.UseCommandIDs(command.IDs)
	if headless {
		if err := mcp.Check(cfg.MCP.Enabled); err != nil {
			return err
		}
	}

	stateDir, err := cfg.StateDir()
	if err != nil {
		return fmt.Errorf("state path: %w", err)
	}
	cacheDir, err := cfg.CacheDir()
	if err != nil {
		return fmt.Errorf("cache path: %w", err)
	}
	storage.UseDirs(stateDir, cacheDir)
	if err := storage.EnsureDirs(); err != nil {
		return fmt.Errorf("storage: %w", err)
	}
	unlock, err := storage.Lock(stateDir)
	if err != nil {
		return err
	}
	defer unlock()

	logFile, logger, err := setupLogger()
	if err != nil {
		return err
	}
	if logFile != nil {
		defer logFile.Close()
	}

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
	client.UseCacheDir(cacheDir)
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

	if headless {
		return serveHeadless(client, cfg, logger)
	}
	p := tea.NewProgram(app.New(cfg, theme, client, logger), tea.WithAltScreen())
	_, err = p.Run()
	return err
}

func serveHeadless(client *matrix.Client, cfg config.Config, logger *slog.Logger) error {
	ctx := client.Context()
	if client.HasToken() {
		if err := client.Resume(ctx, cfg.Account.Homeserver, cfg.Account.UserID); err != nil && logger != nil {
			logger.Info("resume", "err", err)
		}
	}
	return mcp.Serve(ctx, client, cfg.Account, app.Version(), logger)
}

func parseArgs(args []string) (bool, string, error) {
	fs := flag.NewFlagSet("nurimat", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var headless bool
	var configPath string
	fs.BoolVar(&headless, "headless", false, "speak MCP on stdin and stdout instead of the terminal UI")
	fs.StringVar(&configPath, "config", "", "path to config.toml")
	fs.StringVar(&configPath, "c", "", "path to config.toml")
	if err := fs.Parse(args); err != nil {
		return false, "", err
	}
	if fs.NArg() != 0 {
		return false, "", fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	return headless, configPath, nil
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
	logger := slog.New(slog.NewTextHandler(f, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)
	return f, logger, nil
}
