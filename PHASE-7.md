# Phase 7 — Stdio MCP

Build order for naming-bible section 11 in NuriMat. The terminal client stays as it is. This phase adds a headless process an agent can run.

**Done when:** `nurimat --headless` with `[mcp] enabled = true` speaks MCP on stdin and stdout, logs stay off that stream, a disabled headless launch exits with an error on stderr, `--config` selects the TOML file, and two processes can use two state directories.

No new Matrix feature. Do not vendor-edit mautrix. Do not import gomuks. The password is still never written to a TOML file. Build and test with `CGO_ENABLED=0` and `-tags goolm`.

## Config

Add `[mcp]` to the config. `enabled` is a bool and defaults to false. A missing table stays false. `Save` writes the key.

```toml
[mcp]
enabled = false
```

`[paths]` already has `url_grabber` and `messages`. Add `state` and `cache` beside them. Do not rename or drop the two existing keys.

```toml
[paths]
url_grabber = ""
messages = ""
state = ""
cache = ""
```

Empty `state` is `~/.local/state/nurimat`. Empty `cache` is `~/.cache/nurimat`. A leading `~` is the home directory, the same rule as the grabber path. `storage.DBPath`, the log file, `crypto.db`, and the media cache use those resolved directories.

## Launch

`cmd/nurimat` parses flags before it opens the database.

| Argument | Effect |
|----------|--------|
| `--headless` | Do not start the terminal UI |
| `--config <path>` | This TOML file for this process. `-c <path>` is the same |

The default config path stays `~/.config/nurimat/config.toml`. Themes still load from `~/.config/nuri/themes/` after the app directory.

Without `--headless`, start the terminal UI as today. Do not speak MCP on that process, even when `enabled` is true. The UI keeps stdin and stdout.

`--headless` with `enabled` false exits immediately, status non-zero. Stderr says MCP is disabled. Stdout stays empty.

`--headless` with `enabled` true serves MCP. Stdout is only the MCP stream. Logs go to `nurimat.log` in the state directory, never to stdout.

## One process per state directory

Two copies need two config files and two state directories, as in the bible:

```
nurimat --headless --config ~/.config/nurimat/work.toml
nurimat --headless --config ~/.config/nurimat/personal.toml
```

Take an exclusive lock in the state directory when the process opens it. A second process that finds the lock exits non-zero and names the directory on stderr. Release the lock on exit.

## Server

Put the server in `internal/mcp`. Do not put it in `internal/config` or `internal/ui`. One file per concern, not `phase7.go`.

Use the official Go MCP SDK if its license is on the allowed list in naming-bible section 9. Record that license in the change that adds the module. If it is not allowed, stop and say so. Do not write a private JSON-RPC stack.

The transport is stdio. The process resumes the stored session for that state directory and keeps sync running, the same session the UI would resume. There is no token yet when the tools below still answer, and `login` can create the session.

Tool names are NuriMat's. The first set:

| Tool | Does |
|------|------|
| `status` | Homeserver, user id, device id, and whether sync is running |
| `list_rooms` | Joined rooms: id, label, direct, encrypted |
| `list_messages` | Recent messages in one room |
| `list_members` | Joined members of one room |
| `send_message` | Send `m.text` to a room. `/me ` and `/notice ` keep today's meaning |
| `join_room` | Join a room id or alias |
| `leave_room` | Leave a room and drop it from `m.direct` when it is a direct chat |
| `login` | Password login for this call. The password is an argument, not a config field, and is not written to TOML |

Do not add tools for encryption setup, device deletion, reports, or the URL grabber in this phase.

## Docs and check

- `configs/example.toml` and the config example in `nurimat.PLAN.md` show `[mcp]` and the two new path keys.
- README says, in a few sentences, that an agent runs `nurimat --headless` when `[mcp] enabled` is true, and that the terminal launch never speaks MCP.
- `docs/spec.md` notes the launch arguments and that MCP is local, not a Matrix endpoint.
- `AGENTS.md` lists `internal/mcp`.
- `go test ./...` with `CGO_ENABLED=0` and `-tags goolm` covers: missing `[mcp]` stays off, an empty `state` path is the XDG directory, a set `state` path is used for the database, a headless launch with MCP off returns an error and does not open the UI, and `list_rooms` on a database with one stored room returns that room.
- A live homeserver is not required for those tests. Say so when they pass.

## Not in this phase

- MCP inside the terminal UI
- Tools beyond the table above
- A shared `nuri` module
- HTTP or SSE transports
- Changing the URL grabber or saved-message paths
