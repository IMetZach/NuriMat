# NuriMat

NuriMat is the Matrix client in the NuriNet suite. It runs in the terminal: a room list, the open chat, and the people in that room.

You log in with a password, or with SSO when the homeserver offers it. The password is never written to the config file. Joined rooms stay in sync. Direct messages and group chats sit in their own bands, and each space is a tree of its channels.

The checklist is [nurimat.PLAN.md](nurimat.PLAN.md). The calls this binary makes are [docs/spec.md](docs/spec.md).

NuriMat is released under GPL-3.0-or-later. See [LICENSE](LICENSE).

## Chat

- Send text, emotes (`/me `), and notices (`/notice `).
- Edits replace a line. Replies quote the parent. Reactions show a count. A thread opens in its own buffer.
- A code block is drawn as a frame. The language is on the frame when the message names one.
- Images, files, audio, video, locations, and stickers show their text label. Upload and download use a local path.
- Unread counts and mentions show on the room list. Presence, typing, and read receipts show in the room.

## Rooms and people

- The command palette (`Ctrl+P`) creates, joins, leaves, and forgets rooms, and invites, kicks, or bans people.
- Kick, ban, ignore, verify, and mutual rooms search the people in the open room.
- The quick switcher (`Ctrl+K`) lists joined chats and skips space names.
- A cyan diamond marks an encrypted room. A yellow diamond marks a favourite.

## Encryption

Encrypted rooms are decrypted with Megolm. The palette sets up recovery, unlocks a recovery key, and compares SAS emoji. A message from a device that is not cross-signed is marked untrusted, and room keys are withheld from those devices. A changed cross-signing key is shown on the status line.

## Files NuriMat writes

Toggle URL grabber saves new `http` and `https` links from the open chat into `$HOME/NuriNet/NuriMat/<channel>.txt`. It is off until that chat, or `[features] url_grabber`, turns it on. The status line says when the open chat is grabbing.

Save message writes the selected message to `<event id>.txt` in that same directory.

`[paths] url_grabber` and `[paths] messages` change those directories. Leave `messages` empty to keep it on the grabber path.

## Supported spec

NuriMat targets the Client-Server API CLI profile, plus the optional modules a terminal client needs:

- Instant messaging, direct messages, presence, receipts, and typing
- Room history visibility and room upgrades
- End-to-end encryption
- Spaces, the ignore list, and room tags
- Search, devices, and SSO (`m.login.sso`, not full OIDC)
- Mutual rooms and reports
- A local URL grabber, off by default

Push notifications, guest access, OpenID, third-party invites, and policy lists are out of scope. The endpoint list is [docs/spec.md](docs/spec.md).

## Build

```
make
./bin/nurimat
```

`make test` runs the unit tests. An integration test that logs in and sends a message stays skipped unless `NURIMAT_INTEGRATION=1`, with `NURIMAT_HOMESERVER`, `NURIMAT_USER`, and `NURIMAT_PASSWORD` set. The password is an environment variable, not a file in the repo.

`make` builds with `CGO_ENABLED=0` and `-tags goolm`, which is the pure-Go Olm. The pickle key and `crypto.db` stay in `~/.local/state/nurimat/`, mode `0600`.

## Config

`~/.config/nurimat/config.toml`. A missing file still starts. Copy [configs/example.toml](configs/example.toml) when you want a homeserver and user id filled in. The access token and the Olm pickle key live in `~/.local/state/nurimat/nurimat.db`.

Themes load from `~/.config/nurimat/themes/`, then `~/.config/nuri/themes/`, then the built-in `monokai-neon` theme.

`[keybindings.commands]` lists every palette command. Leave a value empty to keep that command unbound. The version is read from `VERSION`. About shows the name, version, source, and license.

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
| `Ctrl+R` | Reply to the selected message |
| `Ctrl+E` | Edit the selected message |
| `Ctrl+Y` | React to the selected message |
| `Ctrl+X` | Redact the selected message |
| Space | Fold or unfold the selected space |
