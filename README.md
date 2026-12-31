# NuriMat

Decentralized. Neon. Terminal.

NuriMat is the Matrix client in the [NuriNet](https://github.com/IMetZach/NuriNet) suite. You get a room list, the conversation, and the people in the room you have open. Say it *NOO-ree-mat*.

It is free software, GPL-3.0-or-later. The license text is [LICENSE](LICENSE).

## What you can do

Colors come from a theme. NuriMat ships with monokai-neon, and you can add your own.

One config file is enough, and a missing file still starts. NuriMat asks for the password in the terminal and never writes it into that file. Keys can be changed there too.

Direct chats stay in their own list, apart from group chats. A space you have joined shows up as a tree of its channels.

You can edit a message, reply to one, leave a reaction, or open a thread on its own. An edit shows the new text, marked as edited. A block of code is drawn as a frame, with the language on the frame when the message names one.

Encrypted rooms are read on this device. You can set up recovery and check another person with emoji.

See who is online, who is typing, and who has read the conversation. Log in with a password, or with single sign-on when the homeserver offers it.

Save the links posted in a chat to a text file, one file per room. That stays off until you turn it on for that chat, or for every chat. You can also save the selected message to a file named with that message's id.

Press `Ctrl+P` and the command palette opens: create or join a room, invite or remove someone, search, and the other actions. `Ctrl+K` jumps straight to a chat.

## The rest of the suite

NuriMat is one app in NuriNet. The others, including the ones still on the way, are introduced on the [NuriNet page](https://github.com/IMetZach/NuriNet).

Questions and ideas about NuriMat belong with the rest of the suite. Use [Discussions on NuriNet](https://github.com/IMetZach/NuriNet/discussions).

## Keys

| Key | Action |
|-----|--------|
| `Ctrl+K` | Jump to a joined room. `Command+K` does the same when the terminal forwards it |
| `Ctrl+P` | Command palette |
| `Ctrl+B` | Hide or show the room list |
| `Ctrl+Shift+B` | Hide or show the member list. The terminal has to send that chord on its own. Otherwise it arrives as `Ctrl+B` |
| `?` | Help |
| `q` | Quit, when you are not typing |
| `j` / `k` | Move in the room list |
| `Ctrl+[` / `Ctrl+]` | Select a message, including while typing. Many terminals send `Ctrl+[` as Escape, so that one needs the terminal's modified-key sequence. `Ctrl+]` works on its own |
| `[` / `]` | Select a message, when the room list is focused |
| `Ctrl+R` | Reply to the selected message |
| `Ctrl+E` | Edit the selected message |
| `Ctrl+Y` | React to the selected message |
| `Ctrl+X` | Redact the selected message |
| Space | Fold or unfold the selected space |

## Try it

```bash
make
./bin/nurimat
```

`make test` runs the unit tests. GitHub Actions runs them with `GOTOOLCHAIN=local` on Linux and macOS for every push and pull request, and rejects a patch-level `go` directive or a `toolchain` line. The `go` line in `go.mod` is major.minor only and matches every NuriNet module. A test that logs in and sends a message stays skipped unless `NURIMAT_INTEGRATION=1`, with `NURIMAT_HOMESERVER`, `NURIMAT_USER`, and `NURIMAT_PASSWORD` set. The password is an environment variable, not a file in the repo.

Settings live in `~/.config/nurimat/config.toml`. Copy [configs/example.toml](configs/example.toml) when you want a homeserver and user id filled in. `--config` and `-c` select a different file. The access token stays in the state database, not in the config. One process holds each state directory.

Themes load from `themes/` beside the config file, then `~/.config/nuri/themes/`, then the themes built into the binary. monokai-neon is built in.

The version comes from `VERSION`. `make build` stamps it into the binary, so an installed copy needs no file beside it. About shows the name, version, source, and license. Notable changes are in [CHANGELOG.md](CHANGELOG.md).

## For agents

An agent runs `nurimat --headless` when MCP is turned on in the config. That process speaks on stdin and stdout: rooms, messages, members, and sending. The ordinary terminal launch never does that, even when the switch is on. Copy [configs/mcp.json](configs/mcp.json) to `.cursor/mcp.json` and set `command` to the `nurimat` binary. Leave any other headless NuriMat stopped while the agent is connected. One process holds each state directory.

The endpoint list for people reading the Matrix spec is [docs/spec.md](docs/spec.md). Push notifications, guest access, and a few other homeserver features are out of scope for this client.
