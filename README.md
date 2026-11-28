# NuriMat

A Matrix client for the terminal, from the NuriNet suite. You get a room list, the conversation, and the people in that room.

NuriMat is released under GPL-3.0-or-later. See [LICENSE](LICENSE).

### Features

**Themable**

Colors come from a theme. NuriMat ships with monokai-neon, and you can add your own theme file.

**Easy to configure**

One config file is enough, and a missing file still starts. The password is asked in the terminal and is never written into that file. Keys can be changed there too.

**URL grabber**

Save the links posted in a chat to a text file, one file per room. It stays off until you turn it on for that chat, or for every chat.

**Save messages**

Save the selected message to a text file named with that message's id.

**End-to-end encryption**

Encrypted rooms are decrypted on this device. You can set up recovery and check another person with emoji.

**Spaces**

A space you have joined shows up as a tree of its channels.

**Direct messages**

Direct chats stay in their own list, apart from group chats. Leaving one keeps it off that list after a restart.

**Threads, edits, replies, and reactions**

Edit a message and the line shows the new text, marked as edited. Reply to one, leave a reaction, or open a thread on its own.

**Code blocks**

A block of code is drawn as a frame. When the message names a language, that name is on the frame.

**Command palette**

Create or join a room, invite or remove someone, search, and the other actions live in one list. Reload UI redraws the screen when the terminal has changed size. A quick switcher jumps straight to a chat.

**Single sign-on**

Log in with a password, or with single sign-on when the homeserver offers it.

**Presence, typing, and read receipts**

See who is online, who is typing, and who has read the conversation.

**For agents**

An agent runs `nurimat --headless` when `[mcp] enabled` is true. That process speaks MCP on stdin and stdout: rooms, messages, members, and sending. The ordinary terminal launch never speaks MCP, even when that switch is on. Copy [configs/mcp.json](configs/mcp.json) to `.cursor/mcp.json` and set `command` to the `nurimat` binary. `[mcp] enabled` in `config.toml` has to be true. One process holds each state directory, so leave any other `nurimat --headless` stopped while the agent is connected.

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

`~/.config/nurimat/config.toml`. A missing file still starts. Copy [configs/example.toml](configs/example.toml) when you want a homeserver and user id filled in. `--config` and `-c` select a different TOML file. The access token and the Olm pickle key live in `~/.local/state/nurimat/nurimat.db`. `[paths] state` and `[paths] cache` can point those directories somewhere else. One process holds each state directory.

Themes load from `themes/` beside the config file, then `~/.config/nuri/themes/`, then the built-in `monokai-neon` theme. The default config directory is `~/.config/nurimat/`.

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
