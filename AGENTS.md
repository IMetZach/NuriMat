# Agent notes — nurimat

## Project

- **Binary:** `nurimat` (display: NuriMat)
- **Module:** `github.com/IMetZach/NuriMat`
- **Suite:** NuriNet
- **Plan:** [plans/NuriMat](https://github.com/IMetZach/NuriMeta/tree/main/plans/NuriMat) in NuriMeta. This repository keeps no plan or phase files. Check a box there when a feature lands
- **Scope now:** Phases 0–7 are in the client. Stdio MCP is [PHASE-7.md](https://github.com/IMetZach/NuriMeta/blob/main/plans/NuriMat/PHASE-7.md). Phase 0 is [PHASE-0.md](https://github.com/IMetZach/NuriMeta/blob/main/plans/NuriMat/PHASE-0.md)
- **Go version:** the `go` line in `go.mod` is major.minor only (never a patch) and the same in every NuriNet module (NuriX, LibNuri, NuriMat). Do not add a `toolchain` line. Never bump it in this repository alone. CI builds with `GOTOOLCHAIN=local`. The rule and the update procedure are in [conventions.md](https://github.com/IMetZach/NuriMeta/blob/main/docs/conventions.md#go-version)
- **Olm:** build and test with `CGO_ENABLED=0` and `-tags goolm` (see the Makefile). That selects mautrix's pure-Go Olm. Do not link libolm

## Conventions

- Language: Go
- TUI: Charm Bubble Tea, Bubbles, and Lip Gloss
- Matrix: `maunium.net/go/mautrix`, unmodified. Do not import gomuks
- Config: koanf + TOML, `~/.config/nurimat/`. The password is never written there
- State: SQLite at `~/.local/state/nurimat/nurimat.db`, file mode `0600`
- Logging: `log/slog` in the state directory
- Command palette: `Ctrl+P`. Quick switcher: `Ctrl+K`
- Default theme: `monokai-neon`
- License: GPL-3.0-or-later. Every new Go file starts with the copyright and SPDX header

## Changelog

`CHANGELOG.md` is the running log of notable changes. It follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/): `[Unreleased]` at the top, then one heading per version, newest first, with an ISO date and compare links at the bottom.

- In the same change that a person would notice, add a bullet under the matching category in `[Unreleased]`. Do not wait for a release, and do not dump the git log.
- Group bullets under `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, or `Security`. Omit a category that has no bullets.
- A release moves `[Unreleased]` into `## [YY.MM] - YYYY-MM-DD` (or `YY.MM.P` for a second release in that month) and updates the compare links. Change `VERSION` in that same change. Do not prefix the version with `v`.
- Keep released headings. Correct a heading only when it is inaccurate.
- Do not generate this file from a workflow, and do not let a workflow overwrite it. `.github/workflows/test.yml` tests and builds only. It reads `CHANGELOG.md` only to confirm the file is still the hand-maintained log.

## Layout

```
cmd/nurimat/        entrypoint
internal/app/       Bubble Tea model, layout, keys
internal/command/   aliases the LibNuri palette registry; this app registers commands and bindable ids
internal/config/    XDG paths and TOML
internal/ui/        styles; the theme type and loader come from LibNuri
internal/matrix/    Client-Server client. One feature per file
internal/mcp/       stdio MCP server
internal/storage/   XDG paths and SQLite
docs/spec.md        Client-Server calls this phase speaks
```

Library names follow the NuriNet naming bible, section 8. Do not add `phaseN` files. Feature files in `internal/matrix` (`client.go`, `sync.go`, `rooms.go`, `messages.go`, `direct.go`, `presence.go`, `receipts.go`, `typing.go`, `history.go`, `backfill.go`, `membership.go`, `power.go`, `edits.go`, `replies.go`, `reactions.go`, `threads.go`, `unread.go`, `media.go`, `format.go`, `calls.go`, `crypto.go`, `ignore.go`, `tags.go`, `search.go`, `devices.go`, `sso.go`, `mutual.go`, `report.go`, `packs.go`, `emoji.go`, `grab.go`, `save.go`) are named for the capability they own. `internal/mcp` is the stdio server (`github.com/modelcontextprotocol/go-sdk`, Apache-2.0 with residual MIT). The pickle key and `crypto.db` stay in the state directory, mode `0600`, and never in `config.toml`. The version is the root `VERSION` file, not a second hard-coded copy. `make build` stamps it into the binary with `-ldflags -X`, and the binary falls back to reading the file.

## Shared libraries

Shared packages live in LibNuri (`github.com/IMetZach/LibNuri`): the palette registry (`command`), the theme type and loader with the embedded `monokai-neon` palette (`theme`), and the XDG directory helpers (`xdg`). Protocol code stays in this repository.
