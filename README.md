# NuriMat

NuriMat is the Matrix client in the NuriNet suite. It is a terminal UI: a room list, the open chat, and the people in that room.

This tree logs in with a password, syncs joined rooms, and sends plain text, emotes, and notices. The left sidebar keeps direct messages and multi-user chats together, then lists each Matrix space as a tree of joined channels and subspaces. The command palette can start a direct chat, create or join a room, invite, leave, forget, knock, kick, ban, redact, and load earlier history. Presence, typing, and read receipts are shown in the room. Images, files, audio, video, locations, and stickers show their text label. Encryption comes later. The checklist is [nurimat.PLAN.md](nurimat.PLAN.md). The build order is [PHASE-0.md](PHASE-0.md). What this binary speaks today is [docs/spec.md](docs/spec.md).

NuriMat is released under GPL-3.0-or-later. See [LICENSE](LICENSE).

## Build

```
make
./bin/nurimat
```

`make test` runs the unit tests.

## Config

`~/.config/nurimat/config.toml`. A missing file still starts. Copy [configs/example.toml](configs/example.toml) when you want a homeserver and user id filled in. The password is asked in the terminal and is never written to that file. The access token lives in `~/.local/state/nurimat/nurimat.db`.

Themes load from `~/.config/nurimat/themes/`, then `~/.config/nuri/themes/`, then the built-in `monokai-neon` theme.

## Keys

| Key | Action |
|-----|--------|
| `Ctrl+K` | Jump to a joined room. `Command+K` does the same when the terminal forwards it |
| `Ctrl+P` | Command palette |
| `Ctrl+B` | Hide or show the room list |
| `Ctrl+Shift+B` | Hide or show the member list. The terminal has to send that chord on its own (xterm modifyOtherKeys or the kitty keyboard protocol). Otherwise it arrives as `Ctrl+B` |
| `?` | Help |
| `q` | Quit, when you are not typing |
| `j` / `k` | Move in the room list |
| `[` / `]` | Select a message, when the room list is focused |
| Space | Fold or unfold the selected space |

In the composer, `/me ` sends an emote and `/notice ` sends a notice.
