# NuriMat – Matrix Terminal Client
**Implementation Plan**

**Official Name:** `nurimat` (display: NuriMat)
**Suite:** NuriNet
**License:** GPL-3.0-or-later (see `../naming-bible.md` section 9)
**Naming Authority:** See `../naming-bible.md` (single source of truth)
**Spec:** [Matrix Specification](https://spec.matrix.org/latest/) v1.19

**Goal:** A Matrix client written in Go that runs entirely in the terminal. It lives in TMUX sessions, shares UI and config conventions with the rest of the NuriNet family (nurix, nuriwire, soripulse), and implements the Matrix **CLI** feature profile plus the optional modules a terminal daily driver actually needs.

**Target users:** Power users who live in the terminal, want end-to-end encryption, rooms, history, and a command palette.

**Visual identity:** Monokai-inspired dark default with neon cyan/magenta cyberpunk accents (fully customizable themes).

---

## 1. Shared NuriNet Conventions

These match every app in the suite (nurix, nurimat, nuriwire, soripulse):

- **Language:** Go (1.22+)
- **License:** GPL-3.0-or-later. Source files carry a copyright line and `SPDX-License-Identifier: GPL-3.0-or-later`. The repo root ships the GPL-3 text as `LICENSE`.
- **Command Palette:** Global keybinding (default `Ctrl+P` or `Ctrl+Shift+P`). Fuzzy-searchable list of all actions.
- **Quick switcher:** `Ctrl+K`, and `Command+K` on macOS when the terminal forwards that key. Fuzzy jump to a joined chat or channel, ordered by most recent activity. This is separate from the command palette.
- **Configuration Layout (XDG Base Directory):**
  - Shared ecosystem root (optional): `~/.config/nuri/`
  - Per-app: `~/.config/nurimat/` (or `$XDG_CONFIG_HOME/nurimat`)
  - Common structure:
    ```
    config.toml          # main settings (homeserver, UI theme, keybindings)
    accounts/            # per-account files or one accounts.toml
    themes/              # theme files (can also load from ~/.config/nuri/themes/)
    ```
  - Cache and state use XDG cache and state homes (`~/.cache/nurimat/`, `~/.local/state/nurimat/`), including the sync token, media files, and crypto store.
  - Prefer a shared internal package (or future `nuri` common module) for config loading, theme handling, and command-palette helpers.
- **UI Configuration:** Standard theme system (colors, borders, status bar, sidebars). Themes loadable and switchable at runtime and shareable across the suite. Default theme: `monokai-neon`.
- **Keybindings:** Configurable, with a help overlay (`?` or `Ctrl+/`). Defaults include hiding the left sidebar (`Ctrl+B`) and the right sidebar (`Ctrl+Shift+B`).
- **Logging:** `log/slog` to file, plus an optional TUI log pane.
- **TMUX awareness:** Optional (status line, session naming). The client runs without it.
- **Packaging targets:** RPM, .deb, Homebrew, plus Omarchy, Fedora, and Ubuntu as in the naming bible.

See `naming-bible.md` for naming, pronunciation, package names, library layout, and license rules.

---

## 2. Recommended Tech Stack

### Core
- **Matrix library:** [`mautrix-go`](https://github.com/mautrix/go) (`maunium.net/go/mautrix`), MPL-2.0. Depend on it as a module. Do not vendor it and edit those files. The naming bible allows MPL-2.0 only while the MPL files stay unmodified and keep their notice. If a change to mautrix itself is required, replace the dependency instead of patching it in-tree.
- **Do not copy gomuks.** That client is AGPL, which the naming bible rejects because linking it would force the suite onto AGPL.
- **TUI:** Charmbracelet Bubble Tea, Bubbles, and Lip Gloss. Same stack as NuriX.
- **Config:** `github.com/knadh/koanf` + TOML.
- **Fuzzy search:** `github.com/sahilm/fuzzy` or `github.com/charmbracelet/bubbles/list`.
- **Encryption:** mautrix’s crypto support for Olm and Megolm (Apache-2.0 primitives underneath). Keep third-party license notices. Follow the Client-Server API’s recommended client behaviour from v1.18: create cross-signing keys when missing, keep them in secret storage, and withhold room keys from devices that are not cross-signed.
- **Media:** `net/http` against the content repository (`mxc://` download and upload).
- **Local store:** SQLite (`modernc.org/sqlite`, BSD plus the SQLite public-domain dedication) for the sync timeline, room list, and crypto store.

### Development
- Go modules
- `golangci-lint`
- Table-driven tests for parsing and rendering
- Integration tests against a local Synapse or Dendrite, gated like NuriX (`NURIMAT_INTEGRATION=1`)

---

## 3. High-Level Architecture

```
┌──────────────────────────────────────────────────────────────────┐
│                        TUI Layer (Bubble Tea)                    │
│  ┌──────────────┐  ┌────────────────────┐  ┌──────────────────┐  │
│  │ Left sidebar │  │ Chat buffer        │  │ Right sidebar    │  │
│  │ DMs, groups, │  │ + input            │  │ Members of the   │  │
│  │ space tree   │  │                    │  │ open room        │  │
│  └──────────────┘  └────────────────────┘  └──────────────────┘  │
│  Overlays: Command Palette (Ctrl+P), Quick Switcher (Ctrl+K)     │
│  ┌──────────────────────────────────────────────────────────────┐│
│  │ Status Bar / Typing / Receipts / Encryption Indicators       ││
│  └──────────────────────────────────────────────────────────────┘│
└────────────────────────────┬─────────────────────────────────────┘
                             │ timeline events
┌────────────────────────────▼────────────────────────────────┐
│                     Application Core                        │
│  - Session and device id                                    │
│  - Command Registry (feeds the Palette)                     │
│  - Room list, recency, unread, highlights                   │
└────────────────────────────┬────────────────────────────────┘
                             │
┌────────────────────────────▼────────────────────────────────┐
│                  Matrix layer (mautrix-go)                  │
│  - Discovery, login, /sync, /messages                       │
│  - Room membership and state                                │
│  - Olm / Megolm, to-device, cross-signing                   │
└─────────────────────────────────────────────────────────────┘
                             │ Client-Server API only
                             ▼
                        homeserver
```

**Design rules:**
- Every action registers in the command registry and shows up in the palette.
- One feature per file. Names describe the capability (`sync.go`, `rooms.go`, `crypto.go`). Implementation phases are this checklist. They are not directories or file names. See naming-bible section 8.
- The UI reacts to sync: new events, presence, typing, receipts, membership.

### Terminal layout

Three columns. Either sidebar can be hidden on its own. The chat buffer takes the freed columns. The help overlay lists the bindings. Widths and visibility live in config and survive a restart.

**Left sidebar.** Two bands:

1. **Direct messages**, then **group chats**. A direct message is a room in `m.direct` with one other person. A group chat is any other joined room that is not a channel inside a space. Each band is sorted by most recent activity.
2. **Servers.** Matrix has no Discord-style server object. A server in this sidebar is a joined [Space](https://spec.matrix.org/latest/client-server-api/#spaces). Under each space is a tree of the joined rooms and nested spaces inside it. Those rooms are the channels. A room that sits in a space is listed in that tree, and is not repeated in the group-chat band.

Until a room is known to be inside a joined space, it stays in the group-chat band. The three-column frame is there from the first screen.

**Center.** The open room: timeline, input, typing line.

**Right sidebar.** Joined members of the open room. One line per member: display name, and a presence marker once presence is implemented. The list scrolls. A direct message shows the other person here too.

**Quick switcher (`Ctrl+K`, and `Command+K` on macOS when the terminal delivers it).** An overlay, not a sidebar. It lists every joined chat and channel, most recent first. Typing fuzzy-filters that list. Enter opens the selected room and closes the overlay. It does not run commands. `Ctrl+P` remains the command palette.

**Sidebar toggles.**

| Key | Action |
|-----|--------|
| `Ctrl+B` | Hide or show the left sidebar |
| `Ctrl+Shift+B` | Hide or show the right sidebar |

Both bindings are configurable.

---

## 4. Spec Scope

NuriMat speaks three parts of the spec:

- **Client-Server API** — the whole client
- **Olm & Megolm** — end-to-end encryption, in its own phase
- **Appendices** — identifier grammar and canonical JSON, used while implementing the above

The homeserver owns federation. NuriMat does not implement the Server-Server API, the Application Service API, the Push Gateway API, or room-version algorithms. A room upgrade reads the successor the server already chose.

### 4.1 Core Client-Server behavior

This is in place before the feature modules. It is what `/sync` and room membership require.

- Homeserver discovery (`.well-known/matrix/client`), `GET /_matrix/client/versions`, capabilities
- Password login, token refresh, logout, `whoami`, one persistent `device_id` stored with the account
- `GET /sync` with a filter, and `GET /messages` pagination (“fetch more history”)
- Rooms: create, join by room id or alias, leave, invite, forget, knock, kick, ban
- Power levels enough to know whether the local user can send, invite, redact, kick, or ban
- State a text UI needs: name, topic, canonical alias, membership
- Redaction of events, including the local user’s own messages
- Profiles: display name, and avatar as an `mxc://` URL kept as metadata (no image rendering)

### 4.2 CLI profile (compliance floor)

The Client-Server API defines feature profiles. The **CLI** column is the compliance target for a text terminal. These modules are Required there:

| Module | What NuriMat does |
|--------|-------------------|
| Instant messaging | Send and render `m.text`, `m.emote`, and `m.notice`. `m.image`, `m.file`, `m.audio`, `m.video`, and `m.location` show the plain-text `body`. `formatted_body` HTML keeps bold, italic, inline code, and quote. A preformatted or fenced code block is a frame, with the language on the frame when the message names one. |
| Direct messaging | `m.direct` account data. A DM is a room in the list, marked as a person. |
| Presence | Show and set online, unavailable, and offline. |
| Receipts | Send and display read receipts. |
| Typing notifications | Show “user is typing” and send typing while composing. |
| Room history visibility | Honor `m.room.history_visibility` when backfilling `/messages`. |
| Room upgrades | Follow the successor room. Stop sending into the old room. |

### 4.3 Optional modules worth building

The spec marks these optional for every profile, including CLI. A terminal daily driver still needs them.

- **End-to-end encryption.** Megolm rooms, device keys, to-device messages, cross-signing, SAS verification, secret storage, and key backup. Encrypted rooms are unusable without this, so it is its own phase. Withhold room keys from devices that are not cross-signed (`m.room_key.withheld` / `m.unverified`). Flag cross-signing key changes. Do not display messages from devices that are not cross-signed as trusted.
- **Edits, rich replies, reactions, and threads.** Edits replace the rendered line. Replies quote the parent as text. Reactions show a count and toggle from the palette. A thread is a sub-buffer on the parent event.
- **Unread markers and mentions.** Room-list badges. A mention highlights the line.
- **Content repository.** Upload and download. Show the local file path. No inline images.
- **Spaces.** Each joined space is a server in the left sidebar, with a tree of its joined channels. A space is that tree, not a separate application.
- **Ignore list, room tags, server-side search, devices.** Tags cover favourite and low priority. Search hits open in the buffer. The device list can rename and delete sessions.
- **SSO / OIDC.** Password login comes first. SSO follows, because many homeservers no longer offer a password. The flow opens a browser and completes in the terminal.
- **Mutual rooms, content reports, and server notices.** Mutual rooms are a profile action. Reports are a palette action. Server notices arrive as ordinary rooms.

### 4.4 Show the event, skip the session

- **VoIP** (`m.call.*`): one status line, “incoming call (unsupported)”. Same treatment NuriX gives Jingle. No WebRTC.
- **Stickers and image packs:** a sticker message renders the plain-text `body` only. There is no sticker picker. Reaction search lists image-pack shortcodes; the picture is not drawn.

### 4.5 Out of scope

- Push notifications
- Guest access
- OpenID
- Third-party invites
- Third-party networks
- Server administration
- Policy servers
- Moderation policy lists

---

## 5. Suggested Directory Structure

```
nurimat/                            # Repository / module root
├── cmd/
│   └── nurimat/
│       └── main.go
├── internal/
│   ├── app/                        # Bubble Tea models, views, update
│   ├── command/                    # Command registry + palette
│   ├── config/                     # XDG + TOML loading
│   ├── ui/                         # Themes, shared widgets, status bar
│   ├── matrix/                     # Session client; one feature per file
│   │   ├── client.go               # login, device id, sync loop
│   │   ├── sync.go                 # /sync filter and timeline apply
│   │   ├── rooms.go                # membership, state, aliases
│   │   ├── messages.go             # send, render, pagination
│   │   ├── crypto.go               # Megolm wiring; Olm stays in mautrix
│   │   └── ...                     # presence, receipts, typing, media
│   └── storage/                    # SQLite timeline, sync token, crypto store
├── themes/                         # Built-in themes (monokai-neon)
├── configs/                        # Example configs
├── docs/
│   └── spec.md                     # Living list of supported spec modules
├── go.mod
├── go.sum
├── Makefile
├── LICENSE                         # GPL-3 text
├── README.md
├── BUILD.md
└── AGENTS.md
```

Library names live in `naming-bible.md` section 8. The phases below are a delivery checklist. They are not directories or file names.

---

## 6. Implementation Phases

### Phase 0 – Login, sync, room list, plain messages

The build order, file layout, and done criteria are in [PHASE-0.md](PHASE-0.md).
- [x] Go module `gitlab.com/nurinet/nurimat` under GPL-3.0-or-later
- [x] Bubble Tea layout: left sidebar, chat buffer, right member sidebar, status bar
- [x] Left sidebar bands for direct messages and group chats, sorted by most recent activity
- [x] Right sidebar lists joined members of the open room
- [x] `Ctrl+B` and `Ctrl+Shift+B` hide the left and right sidebars
- [x] Quick switcher on `Ctrl+K` (and `Command+K` on macOS): fuzzy jump, most recent first
- [x] Command palette with a few real actions (join room, set presence later)
- [x] Config loading (TOML, `~/.config/nurimat/` and optional `~/.config/nuri/`)
- [x] Theme stub, default `monokai-neon`
- [x] Homeserver discovery, `/versions`, password login, persisted `device_id`
- [x] `/sync` filter and a room list from joined rooms
- [x] Send and receive `m.text`, `m.emote`, and `m.notice`
- [x] Display name in the room list and on message lines

### Phase 1 – CLI profile
- [x] Direct messages via `m.direct`
- [x] Presence (show and set)
- [x] Read receipts
- [x] Typing notifications
- [x] Room history visibility on backfill
- [x] Room upgrades: follow the successor, stop sending to the old room
- [x] Join, leave, invite, forget, knock, kick, ban, create room
- [x] Power-level checks before offering those actions
- [x] Redact
- [x] `/messages` pagination (“fetch more history”)
- [x] Non-text messages show their `body` (`m.image`, `m.file`, `m.audio`, `m.video`, `m.location`, stickers)

### Phase 2 – Daily-driver text
- [x] Edits (`m.replace`) update the rendered line
- [x] Rich replies quote the parent as text
- [x] Reactions: count on the line, toggle from the palette
- [x] Threads as a sub-buffer
- [x] Unread markers and mention highlights
- [x] Media upload and download; show the local path
- [x] Inline styling for the small HTML subset in `formatted_body`. A code block is a frame, with the language when the message names one
- [x] VoIP events print “incoming call (unsupported)” and stop there

### Phase 3 – Encryption and verification
- [x] Megolm room encryption and decryption
- [x] Device keys and to-device messages
- [x] Cross-signing, secret storage, and key backup
- [x] SAS verification in the palette or a dedicated view
- [x] Withhold room keys from devices that are not cross-signed
- [x] Warn on cross-signing key changes
- [x] Encryption indicator on the status bar and on each room

### Phase 4 – Spaces, search, devices, SSO

The build order is in [PHASE-4.md](PHASE-4.md).
- [x] Spaces become servers in the left sidebar, each with a tree of joined channels. Those rooms leave the group-chat band.
- [x] Ignore list
- [x] Room tags (favourite, low priority)
- [x] Server-side search
- [x] Device list: rename and delete sessions
- [x] SSO / OIDC login
- [x] Mutual rooms, content reports, server notices as ordinary rooms

### Phase 5 – About, keys, marks, and pickers

The build order is in [PHASE-5.md](PHASE-5.md).
- [x] `VERSION`, changelog, and an About overlay
- [x] Every palette command can be bound under `[keybindings.commands]`
- [x] Encrypted rooms and favourites use one diamond, cyan and yellow
- [x] React searches Unicode emoji and image-pack shortcodes
- [x] Kick, ban, ignore, verify, and mutual rooms search the open room's members

The URL grabber and the quick switcher that skips space names are in the client. `[features] url_grabber` defaults to off. Toggle URL grabber writes `http` and `https` links for that chat to `$HOME/NuriNet/NuriMat/<channel>.txt`. The status line says `url grabber on` when the open chat is grabbing. Save message writes the selected message to `<event id>.txt` in that directory. `[paths] url_grabber` and `[paths] messages` override the two directories. An empty value keeps the default, and an empty messages path follows the grabber path.

### Phase 6 – Coverage

The build order is in [PHASE-6.md](PHASE-6.md).
- [x] `docs/spec.md` describes the client as it is, including a CLI-profile module table
- [x] README has a Supported spec section that points at `docs/spec.md`
- [x] Rendering, edits, replies, and redaction stay covered by a unit test. Do not duplicate tests that already pass
- [x] One integration test, skipped unless `NURIMAT_INTEGRATION=1`
- [x] `internal/config` and `internal/ui` stay free of nurimat-only types so they can move into a shared module later

### Phase 7 – Stdio MCP

The build order is in [PHASE-7.md](PHASE-7.md). Naming-bible section 11 is the rule.
- [x] `[mcp] enabled` defaults to false. A missing table stays off
- [x] `--headless` serves MCP on stdin and stdout. Logs stay in the state directory
- [x] `--headless` with MCP disabled exits non-zero, and the reason goes to stderr
- [x] A launch without `--headless` is the terminal UI and does not speak MCP
- [x] `--config` and `-c` select the TOML file. The default stays `~/.config/nurimat/config.toml`
- [x] `[paths] state` and `[paths] cache` override the XDG directories. Empty keeps the XDG path. `url_grabber` and `messages` stay as they are
- [x] A second process exits if that state directory is already locked
- [x] Tools: `status`, `list_rooms`, `list_messages`, `list_members`, `send_message`, `join_room`, `leave_room`, and `login`. The login password is not written to TOML

---

## 7. Command Palette

Every action is registrable:

```go
type Command struct {
    ID          string
    Title       string
    Description string
    Category    string   // "Room", "Message", "Account", "Encryption", "UI"
    Aliases     []string
    Handler     func(ctx context.Context) error
}
```

- Fuzzy filter on title, description, and aliases
- Keyboard navigation, Enter to run
- Categories for grouping
- Actions that depend on power levels or encryption state hide themselves when they do not apply

`Ctrl+P` runs actions. `Ctrl+K` only jumps to a joined chat or channel. The two overlays do not share a list.

This is the same power-user surface as the rest of NuriNet.

---

## 8. Configuration Example

```toml
# ~/.config/nurimat/config.toml

[ui]
theme = "monokai-neon"
room_list_width = 30
member_list_width = 24
show_room_list = true
show_members = true
message_style = true

[keybindings]
command_palette = "ctrl+p"
quick_switcher = "ctrl+k"       # macOS also binds Command+K when the terminal forwards it
toggle_room_list = "ctrl+b"
toggle_members = "ctrl+shift+b"
next_room = "ctrl+n"
prev_message = "ctrl+["
next_message = "ctrl+]"
reply = "ctrl+r"
react = "ctrl+y"
redact = "ctrl+x"
edit = "ctrl+e"

[account]
homeserver = "https://matrix.example.org"
user_id = "@user:example.org"
# password via prompt; access token stored under XDG state
device_name = "nurimat"

[features]
encryption = true
typing = true
receipts = true
url_grabber = false

[paths]
url_grabber = ""
messages = ""
state = ""
cache = ""

[mcp]
enabled = false
```

Shared themes can live in `~/.config/nuri/themes/` and be referenced by any NuriNet app.

---

## 9. Testing Strategy

- Unit tests for the command registry, config, message rendering, edits, replies, and redaction
- Integration tests against a local Synapse or Dendrite with a password user
- Manual checklist per phase, including one encrypted room once phase 3 lands
- Compare display with Element (text fallback) for edits, replies, reactions, and threads

---

## 10. References

- Matrix spec (v1.19): https://spec.matrix.org/latest/
- Client-Server API, including the CLI feature profile: https://spec.matrix.org/latest/client-server-api/
- Olm and Megolm: https://spec.matrix.org/latest/client-server-api/#end-to-end-encryption
- mautrix-go: https://github.com/mautrix/go
- NuriNet naming bible: `../naming-bible.md`
- NuriX plan, for suite conventions: `../NuriX/xmpp-tui-client-plan.md`

---

## Next steps

Phases 0–7 are in the client. An agent runs `nurimat --headless` when `[mcp] enabled` is true. The terminal launch never speaks MCP. SSO, search, deleting a device, image packs, member search, and the MCP tools still need a homeserver before they are called done by hand.
