# Changelog

All notable changes to NuriMat are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Versions follow the NuriNet `YY.MM` scheme in `VERSION`. Do not prefix a version
with `v`. This repository has no git tags yet, so the compare links at the
bottom use the commits that bound each heading.

`CHANGELOG.md` is a running log. Add a bullet under `[Unreleased]` in the same
change that a person would notice. A workflow must not generate or overwrite
this file.

## [Unreleased]

### Added

- `make build` stamps `VERSION` into the binary. A packaged copy in `/usr/bin`
  reports that version with no `VERSION` file beside it. An unstamped binary
  still reads the file.

### Changed

- About shows `https://github.com/IMetZach/NuriMat`. The source line had been
  the GitLab module URL.
- The built-in `monokai-neon` theme is embedded in the binary. A packaged copy
  no longer looks for a `themes/` directory beside itself. User themes still
  load from `themes/` beside the config file, then `~/.config/nuri/themes/`.
- The README is a product page: what the client does, keys, how to start it,
  and how an agent launches `--headless`. Build notes, including the major.minor
  `go` line, sit further down.
- GitHub Actions runs the tests on Linux and macOS for every push and pull
  request, with `GOTOOLCHAIN=local`, and rejects a patch-level `go` directive
  or a `toolchain` line.
- `CHANGELOG.md` now records the history from the first commit, in Keep a
  Changelog form, with `[Unreleased]` at the top.

## [26.11] - 2026-11-27

First version recorded in this file. `VERSION` is `26.11`. The bullets below
cover the client from the first commit through the work that landed with this
heading, including features that shipped before the file existed.

### Added

- A terminal client with a room list, the open conversation, and the people in
  that room. Direct messages and group chats sit in their own bands, sorted by
  recent activity. Each joined space is a tree of its channels. Either sidebar
  can be hidden. `Ctrl+P` opens the command palette. `Ctrl+K` jumps to a joined
  room.
- Password login. The password is asked in the terminal and is never written
  to `config.toml`. The access token and `device_id` stay in the state
  database. A missing config file still starts. The default theme is
  `monokai-neon`.
- Send and show `m.text`, `m.emote` (`/me `), and `m.notice` (`/notice `).
  Images, files, audio, video, locations, and stickers show their text.
  Earlier history loads from the palette. Room history visibility is honoured
  on backfill. A room upgrade follows the successor and stops sending in the
  old room.
- The palette can create or join a room, start a direct chat, invite, leave,
  forget, knock, kick, ban, and redact. Those membership actions hide when
  this account is below the required power level. A redacted event shows
  `[redacted]`.
- Presence, typing, and read receipts show in the open room. Presence can be
  set to online, unavailable, or offline.
- Edits replace the line. Replies quote the parent. Reactions show a count and
  toggle from the palette. A thread opens as its own buffer. Unread counts and
  mentions mark the room list. Upload and download use a local path. A
  `formatted_body` keeps bold, italic, inline code, and quote. An incoming
  call is one line, `incoming call (unsupported)`.
- `Ctrl+[`, `Ctrl+]`, `Ctrl+R`, `Ctrl+E`, `Ctrl+Y`, and `Ctrl+X` select,
  reply, edit, react, and redact. `[` and `]` still select a message when the
  room list is focused.
- Encrypted rooms are read on this device with Megolm. Until the room key
  arrives the line shows `[encrypted]`. The palette sets up recovery, unlocks
  a recovery key, and compares SAS emoji or decimals. A message from a device
  that is not cross-signed is marked `untrusted`. Room keys are withheld from
  those devices. A changed cross-signing key is shown on the status line.
  `[features] encryption = false` skips encryption. The pickle key and
  `crypto.db` stay in the state directory, mode `0600`. Builds use
  `CGO_ENABLED=0` and `-tags goolm`.
- Ignore hides that person's messages. Favourite and low priority sort a room
  in its band. Search looks through the open room. Devices lists, renames, and
  deletes sessions. Single sign-on is offered when the homeserver has
  `m.login.sso`. Mutual rooms lists chats shared with a member. Report sends
  the selected message to the homeserver. A room tagged as a server notice
  stays in Group Chats and is prefixed `notice`.
- `VERSION` is `26.11`. About in the command palette shows the name, version,
  source, and license.
- Every palette command can be bound under `[keybindings.commands]`. A command
  with no chord stays unbound.
- React searches Unicode emoji and custom emoji from image packs on the
  account. The picture is not drawn. A pack row sends `:shortcode:`.
- Kick, ban, ignore, verify, and mutual rooms search the people in the open
  room.
- Toggle URL grabber saves `http` and `https` links from one chat into
  `$HOME/NuriNet/NuriMat/`. It is off unless that chat or
  `[features] url_grabber` turns it on. The status line says `url grabber on`
  when the open chat is grabbing.
- Save message writes the selected message to `<event id>.txt` in the URL
  grabber directory. `[paths] url_grabber` and `[paths] messages` can change
  those directories.
- `nurimat --headless` speaks MCP on stdin and stdout when `[mcp] enabled` is
  true. The tools are `status`, `list_rooms`, `list_messages`, `list_members`,
  `send_message`, `join_room`, `leave_room`, and `login`. The terminal launch
  does not speak MCP. `--config` and `-c` select the TOML file.
  `[paths] state` and `[paths] cache` override the XDG directories. A second
  process for the same state directory exits and names that directory. The MCP
  library is `github.com/modelcontextprotocol/go-sdk` (Apache-2.0, with
  residual MIT). `configs/mcp.json` is a copy-ready MCP config.
- Reload UI redraws the screen at the current terminal size.
- The README and `docs/spec.md` list the modules this client speaks. An
  integration test stays skipped unless `NURIMAT_INTEGRATION=1`.

### Changed

- A direct chat with no name or alias uses the other member's display name, or
  their user id localpart.
- An encrypted room showed `[encrypted]` and was not decrypted. It is now read
  on this device when encryption is on.
- A favourite was prefixed `fav`. An encrypted room was marked `e2e`. Each now
  uses a diamond: cyan for encryption, yellow for a favourite. `low` and
  `notice` stay words.
- The quick switcher lists joined chats and skips space names. Channels inside
  a space stay listed.
- A code block is drawn as a frame. The language is on the frame when the
  message names one. A plain fenced block is drawn the same way.
- The README moved from a phase checklist to a feature list a person can read
  without the plan files.

### Fixed

- Room-list rows, the transcript, the composer, and diamond marks paint across
  the pane instead of leaving gaps in the theme background.
- An edited message shows the new text and is marked edited.
- Leaving a direct chat removes it from the list, including after a restart.

[Unreleased]: https://github.com/IMetZach/NuriMat/compare/eaeef042110b0b3e03f7cee90c02e097f5db7d7c...HEAD
[26.11]: https://github.com/IMetZach/NuriMat/compare/37e0a01b4575f5582f71031a40db10c91460688f...eaeef042110b0b3e03f7cee90c02e097f5db7d7c
