# Changelog

## 26.11 — 2026-11-27

- About in the command palette shows the name, version, source, and license.
- Every palette command can be bound in the config. A command with no chord stays unbound.
- Encrypted rooms and favourites use a diamond: cyan for encryption, yellow for a favourite.
- React searches Unicode emoji and custom emoji from image packs on the account.
- Kick, ban, ignore, verify, and mutual rooms search the people in the open room.
- Toggle URL grabber saves links from one chat into `$HOME/NuriNet/NuriMat/`. It is off unless that chat or the config turns it on. The status line says when the open chat is grabbing.
- The quick switcher lists joined chats and skips space names.
- A code block is drawn as a frame. The language is on the frame when the message names one.
- Save message writes the selected message to `<event id>.txt` in the URL grabber directory. `[paths]` can change that directory and the grabber directory.
- The README and the spec list the modules this client speaks.
- An edited message shows the new text and is marked edited.
- Leaving a direct chat removes it, including after a restart. Reload UI redraws the screen at the current terminal size.
- `nurimat --headless` speaks MCP on stdin and stdout when `[mcp] enabled` is true. The terminal launch does not. `--config` and `-c` select the TOML file. `[paths] state` and `[paths] cache` override the XDG directories. The MCP library is `github.com/modelcontextprotocol/go-sdk` (Apache-2.0, with residual MIT).
