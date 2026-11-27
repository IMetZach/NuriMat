# NuriMat Phase 0

**Start here.** This is the build order for the first running client. The suite rules live in [nurimat.PLAN.md](nurimat.PLAN.md) and `../naming-bible.md`. Phase 0 does not invent a second layout.

**Done when:** `nurimat` logs into a homeserver with a password, shows joined rooms in the left sidebar, shows members of the open room on the right, sends and receives `m.text`, `m.emote`, and `m.notice`, and can jump to a room with `Ctrl+K`.

Encrypted events render as a single placeholder line, `[encrypted]`. Decryption is phase 3.

---

## What this phase includes

From the phase 0 checklist in the main plan:

- Go module `gitlab.com/nurinet/nurimat`, GPL-3.0-or-later
- Three columns: left sidebar, chat buffer, right member sidebar, plus a status bar
- Direct-message band and group-chat band, each sorted by most recent activity
- `Ctrl+B` and `Ctrl+Shift+B` hide the left and right sidebars
- Quick switcher on `Ctrl+K` (and `Command+K` when the terminal forwards it)
- Command palette on `Ctrl+P` with Join room
- TOML config under `~/.config/nurimat/`, themes also loaded from `~/.config/nuri/themes/`
- Default theme `monokai-neon`
- Homeserver discovery, `/versions`, password login, persisted `device_id`
- `/sync` into the room list
- Display names on rooms and on message lines

`m.direct` is read from sync account data so the two bands are real. Creating a DM, presence, typing, receipts, history pagination, and the space tree stay in later phases. A joined room that is not listed in `m.direct` stays in the group-chat band. There is no server tree yet.

The palette action in this phase is **Join room** (id or alias). Leave, invite, kick, ban, and create room are phase 1.

---

## Libraries

| Dependency | License | Role |
|------------|---------|------|
| `maunium.net/go/mautrix` | MPL-2.0 | Client-Server API. Depend on the module. Do not vendor-edit it. |
| Bubble Tea, Bubbles, Lip Gloss | MIT | TUI |
| `github.com/knadh/koanf/v2` + TOML parser | MIT | Config |
| `github.com/sahilm/fuzzy` | MIT | Quick switcher and palette filter |
| `modernc.org/sqlite` | BSD-3-Clause, SQLite public domain | Sync token, rooms, members, messages |

Do not import gomuks. It is AGPL.

Record these licenses in the commit that adds `go.mod`. Ship `LICENSE` as the GPL-3 text. Copyright line: `NuriNet contributors`. Each new Go file carries:

```go
// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later
```

---

## Files to add

The repo already has a GitLab README stub and `.gitlab-ci.yml`. Replace the README. Keep the existing CI includes and add a job that runs `go test ./...`.

```
cmd/nurimat/main.go
internal/app/app.go          # Bubble Tea model, layout, keys
internal/command/command.go  # registry + fuzzy filter
internal/config/config.go
internal/ui/theme.go
internal/ui/style.go
internal/matrix/client.go    # discovery, login, device id, sync loop
internal/matrix/sync.go      # filter, timeline, account data
internal/matrix/rooms.go     # room list, members, display names
internal/matrix/messages.go  # send m.text / m.emote / m.notice
internal/storage/storage.go  # XDG paths
internal/storage/db.go       # SQLite
themes/monokai-neon.toml
configs/example.toml
docs/spec.md
LICENSE
README.md
AGENTS.md
Makefile
```

Feature files stay named for the capability. No `phase0.go`.

`themes/monokai-neon.toml` uses the same color keys as NuriX (`background`, `foreground`, `cyan`, `magenta`, `accent`, and the rest of that file) so a later shared theme loader can read both.

---

## Build order

### 1. Module and process shell

- `go mod init gitlab.com/nurinet/nurimat`
- `main` creates XDG dirs, opens the slog file under the state dir, loads config, loads the theme, and runs Bubble Tea full-screen.
- On exit, stop sync.

Config matches the example in the main plan: `[ui]`, `[keybindings]`, `[account]`, `[features]`. Password is never written to `config.toml`. Missing config still starts, and the palette can prompt for homeserver, user id, and password.

Keys in this step, even before Matrix is connected:

| Key | Action |
|-----|--------|
| `Ctrl+B` | Toggle left sidebar |
| `Ctrl+Shift+B` | Toggle right sidebar |
| `Ctrl+P` | Command palette |
| `Ctrl+K` | Quick switcher |
| `?` | Help overlay listing these keys |
| `q` | Quit when the palette and switcher are closed |

Sidebar visibility and widths come from config and are written back when toggled.

### 2. Theme and empty layout

Render three columns and a status bar with `monokai-neon`. Empty left sidebar shows the headers **Direct messages** and **Group chats**. Empty right sidebar shows **Members**. The center shows the room name, or “not connected”. Hiding a sidebar gives its width to the center.

### 3. Login and device id

- Resolve the homeserver with mautrix discovery (`.well-known/matrix/client`), then `GET /_matrix/client/versions`.
- If the state DB has an access token, resume with it and `whoami`.
- Otherwise password-login. Send the stored `device_id` when one exists so the homeserver reuses that device. Persist the returned `device_id` and access token in SQLite (`0600` file under `~/.local/state/nurimat/`).
- Status bar shows `@user:server` and the device id after login.

### 4. Sync into the sidebars

Filter: timeline limit about 30 events, membership state included, account data included. Lazy-loading members leaves the right sidebar empty, so phase 0 does not lazy-load.

On each sync:

- Upsert joined rooms. Name comes from `m.room.name`, then the canonical alias, then the room id.
- Apply `m.room.member` for display names. The right sidebar lists joined members of the open room.
- Apply `m.direct`. Rooms in that map are the direct-message band. Every other joined room is a group chat.
- Append `m.room.message` events whose `msgtype` is `m.text`, `m.emote`, or `m.notice`. Store `origin_server_ts` and use the latest timestamp as the room’s recency. Both bands sort by that timestamp, newest at the top.
- `m.room.encrypted` becomes the placeholder body `[encrypted]` and still updates recency.
- Other message types are ignored until phase 1.
- Persist the `next_batch` token and the rows above. A restart resumes from that token and shows the stored timeline.

Opening a room draws the stored messages. The sender label is the member display name, then the user id localpart.

### 5. Send

Enter in the composer sends `m.text`. A body that starts with `/me ` sends `m.emote` without the prefix. `/notice ` sends `m.notice`. The local echo uses the same row shape as a synced event.

### 6. Quick switcher and palette

**Quick switcher.** Overlay listing every joined room, most recent first. Typing fuzzy-filters on display name and room id. Enter opens that room and closes the overlay. Esc closes it. It does not run commands.

**Palette.** Fuzzy list of registered commands. Phase 0 registers:

- Join room (prompt for a room id or alias)
- Toggle left sidebar
- Toggle right sidebar
- Quit

Join calls the Client-Server join endpoint, then opens that room. The room appears in the matching band on the next sync.

### 7. Docs and check

- `docs/spec.md` lists only what this phase speaks: discovery, versions, password login, whoami, sync, join, send `m.room.message` for the three msgtypes, and reading `m.direct`.
- README replaces the GitLab template: what NuriMat is, GPL-3.0-or-later, how to build (`make`), and the config path.
- `AGENTS.md` points at this file and at naming-bible section 8.
- `go test ./...` covers config defaults, band assignment from an `m.direct` map, recency sort, and rendering of text, emote, and notice lines.
- Manual check against a homeserver you control: login, see rooms in the two bands, hide each sidebar, `Ctrl+K` to another room, send a message, restart, and see the message still in the buffer.

---

## Schema

One SQLite file, `nurimat.db`, in the state directory.

- `session`: homeserver, user id, device id, access token, sync token
- `rooms`: room id, name, last activity timestamp, direct flag
- `members`: room id, user id, display name, membership
- `messages`: room id, event id, sender, body, msgtype, timestamp

Event id is unique per room. Sync updates are idempotent.

---

## Explicitly later

Do not build these while finishing phase 0:

- Presence markers, typing, receipts
- Space tree (servers and channels)
- `/messages` backfill, edits, replies, reactions, threads, redaction
- Media upload and download
- Olm, Megolm, verification
- SSO
- Leave, invite, kick, ban, create room, knock
