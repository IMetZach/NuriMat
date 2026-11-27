# NuriMat

NuriMat is the Matrix client in the NuriNet suite. It is a terminal UI: a room list, the open chat, and the people in that room.

This tree logs in with a password, syncs joined rooms, and sends plain text, emotes, and notices. The left sidebar keeps direct messages and multi-user chats together, then lists each Matrix space as a tree of joined channels and subspaces. The command palette can start a direct chat, create or join a room, invite, leave, forget, knock, kick, ban, redact, and load earlier history. Presence, typing, and read receipts are shown in the room. Images, files, audio, video, locations, and stickers show their text label. A code block is drawn as a frame, with the language on the frame when the message names one. Edits replace a line, replies quote the parent, reactions show a count, and a thread opens as its own buffer. Unread counts and mentions show on the room list. Upload and download use a local path. Encrypted rooms are marked with a cyan diamond and decrypted with Megolm. The palette sets up recovery, unlocks a recovery key, and compares SAS emoji. A message from a device that is not cross-signed is marked untrusted, and room keys are withheld from those devices. A changed cross-signing key is shown on the status line. The palette can ignore a member of the open room, mark a room favourite or low priority, search the open room, rename or delete a session, log in with SSO when the homeserver offers it, list mutual rooms, and report a message. Kick, ban, ignore, verify, and mutual rooms search the people in the open room. React searches Unicode emoji and custom emoji shortcodes from image packs. Encrypted rooms and favourites are marked with a diamond, cyan and yellow. About shows the name, version, source, and license. Toggle URL grabber saves new http and https links from that chat into `$HOME/NuriNet/NuriMat/`. It is off until the command or `[features] url_grabber` turns it on, and the status line says when the open chat is grabbing. The quick switcher lists joined chats and skips space names. Save message writes the selected message to `<event id>.txt` in that same directory. The checklist is [nurimat.PLAN.md](nurimat.PLAN.md). The build order is [PHASE-5.md](PHASE-5.md). What this binary speaks today is [docs/spec.md](docs/spec.md).

NuriMat is released under GPL-3.0-or-later. See [LICENSE](LICENSE).

## Build

```
make
./bin/nurimat
```

`make test` runs the unit tests. `make` builds with `CGO_ENABLED=0` and `-tags goolm`, which is the pure-Go Olm. The pickle key and `crypto.db` stay in `~/.local/state/nurimat/`, mode `0600`.

## Config

`~/.config/nurimat/config.toml`. A missing file still starts. Copy [configs/example.toml](configs/example.toml) when you want a homeserver and user id filled in. The password is asked in the terminal and is never written to that file. The access token and the Olm pickle key live in `~/.local/state/nurimat/nurimat.db`.

Themes load from `~/.config/nurimat/themes/`, then `~/.config/nuri/themes/`, then the built-in `monokai-neon` theme. `[keybindings.commands]` lists every palette command. Leave a value empty to keep that command unbound. `[features] url_grabber` defaults to off. `[paths] url_grabber` and `[paths] messages` default to `$HOME/NuriNet/NuriMat`. Leave `messages` empty to keep it on the grabber path. The version is read from `VERSION`.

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
| `Ctrl+[` / `Ctrl+]` | Select a message, including while typing. Configurable as `prev_message` and `next_message`. Many terminals send `Ctrl+[` as Escape, so that one needs the terminal's modified-key sequence (xterm modifyOtherKeys or kitty). `Ctrl+]` works on its own |
| `[` / `]` | Select a message, when the room list is focused |
| `Ctrl+R` | Reply to the selected message (`reply`) |
| `Ctrl+E` | Edit the selected message (`edit`) |
| `Ctrl+Y` | React to the selected message (`react`) |
| `Ctrl+X` | Redact the selected message (`redact`) |
| Space | Fold or unfold the selected space |

In the composer, `/me ` sends an emote and `/notice ` sends a notice.
