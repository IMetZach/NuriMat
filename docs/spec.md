# What NuriMat speaks

NuriMat is a terminal Matrix client. It uses the Client-Server API. This file lists what the binary does today. The sections after the table name the calls, grouped by the phase that added them.

## Modules

The target is the [CLI profile](https://spec.matrix.org/latest/client-server-api/#feature-profiles) plus the optional modules a terminal client still needs.

| Module | In this client |
|--------|----------------|
| Instant messaging | Send and show `m.text`, `m.emote`, and `m.notice`. Images, files, audio, video, locations, and stickers show their text. A code block is a frame, with the language when the message names one. |
| Direct messaging | `m.direct`. A direct chat is a room in the list, marked as a person. |
| Presence | Show and set online, unavailable, and offline. |
| Receipts | Send and show read receipts. |
| Typing | Show typing and send it while composing. |
| Room history visibility | Honor `m.room.history_visibility` when backfilling. |
| Room upgrades | Follow the successor room. Stop sending into the old room. |
| End-to-end encryption | Megolm, device keys, cross-signing, SAS emoji, secret storage, and key backup. |
| Spaces | Each joined space is a tree of channels in the sidebar. |
| Ignore list | Hide an ignored user's messages. |
| Room tags | Favourite and low priority. |
| Search | Server-side search in the open room. |
| Devices | List, rename, and delete sessions. |
| SSO | `m.login.sso` when the homeserver offers it. This is not a full OIDC client. |
| Mutual rooms | Rooms shared with a member of the open room. |
| Reports | Report the selected message. |
| URL grabber | Local. Off unless the room or `[features] url_grabber` turns it on. Save message writes `<event id>.txt` in the same directory unless `[paths] messages` says otherwise. |

Out of scope: push notifications, guest access, OpenID, third-party invites, third-party networks, server administration, and policy lists.

## Discovery and session

- `GET https://<server>/.well-known/matrix/client` when the homeserver is a name, or when a configured URL's host publishes one
- `GET /_matrix/client/versions`
- `POST /_matrix/client/v3/login` with `m.login.password`
- `GET /_matrix/client/v3/account/whoami` when an access token is already stored

The password is prompted in the terminal. The access token and `device_id` are stored in the state database, not in `config.toml`. A later login sends the stored `device_id` so the homeserver reuses that device.

## Sync and rooms

- `GET /_matrix/client/v3/sync` with a filter: timeline limit 30, account data included, room members not lazy-loaded
- The `next_batch` token is stored and sent as `since` on the next run
- `m.room.name`, then `m.room.canonical_alias`. A direct chat with neither uses the other member's display name, or their user id localpart. Anything else falls back to the room id
- `m.room.member` for display names and the member sidebar
- `m.direct` account data marks joined rooms as direct messages. A room id in that list is not created on its own. Every other joined room is a group chat until it is known to sit inside a space
- `m.room.create` with `type: m.space` marks a space
- `m.space.child` and `m.space.parent` build the space tree. Joined channels and subspaces are listed under that space, not in the group-chat band
- `POST /_matrix/client/v3/join/{roomIdOrAlias}`

## Messages

- `PUT /_matrix/client/v3/rooms/{roomId}/send/m.room.message/{txnId}` for `m.text`, `m.emote`, and `m.notice`
- A composer line starting with `/me ` is `m.emote` without that prefix. `/notice ` is `m.notice`
- `m.room.encrypted` is decrypted when encryption is enabled. Until the room key arrives it is shown as `[encrypted]`

## Phase 1

- `POST /_matrix/client/v3/createRoom` for a normal room (`private_chat`) and for a direct chat (`is_direct`, invite, preset `trusted_private_chat`)
- `PUT /_matrix/client/v3/user/{userId}/account_data/m.direct` after creating a direct chat, and again when leaving one so the room is removed. The stored `m.direct` map is read first
- `POST /_matrix/client/v3/rooms/{roomId}/leave`, `POST .../forget`, `POST .../invite`, `POST .../kick`, `POST .../ban`
- `POST /_matrix/client/v3/knock/{roomIdOrAlias}`
- `PUT /_matrix/client/v3/presence/{userId}/status` for `online`, `unavailable`, and `offline`. `m.presence` from `/sync` is shown beside each member
- `POST /_matrix/client/v3/rooms/{roomId}/receipt/m.read/{eventId}` when the open room is showing its latest event
- `PUT /_matrix/client/v3/rooms/{roomId}/typing/{userId}` while the composer has text. `m.typing` is shown above the composer
- `GET /_matrix/client/v3/rooms/{roomId}/messages` with `dir=b` for “Fetch more history”. `m.room.history_visibility` of `joined` or `invited` drops older backfill events. Live timeline events are kept
- `m.room.power_levels` hides invite, kick, ban, and redact in the palette when this account is below the required level
- `PUT /_matrix/client/v3/rooms/{roomId}/redact/{eventId}/{txnId}`. A redacted event is shown as `[redacted]`
- `m.room.tombstone` stores the successor, joins it, and refuses further sends in the old room
- `m.image`, `m.file`, `m.audio`, `m.video`, `m.location`, and `m.sticker` are shown with their `body` text. The file itself is not downloaded

## Phase 2

- `m.replace` updates the target line. The edit event is not a second line. `m.new_content` supplies the new text, and the line is marked `(edited)`. The `* ` fallback is not shown
- A rich reply (`m.in_reply_to` that is not a thread fallback) quotes the parent on the same line and drops the `> ` fallback. Thread replies (`m.thread`) stay out of the main buffer. Open thread in the palette shows that sub-buffer, and sending from there includes the thread relation
- `m.reaction` annotations show as a count on the target. React in the palette sends the key, or redacts it when this account already sent that key
- A new message from someone else bumps that room's unread count. `m.mentions`, the account's user id, or `@room` highlights the line and the room. Opening the room clears the badge
- `POST /_matrix/media/v3/upload` sends a local file as `m.image`, `m.audio`, `m.video`, or `m.file` (32MiB limit). Download writes the `mxc://` content under `~/.cache/nurimat/media/` and the line shows that path
- `formatted_body` HTML keeps bold, italic, inline code, and quote. A `<pre>` block is drawn as a frame, with the language on the top edge when `class` is `language-*`. A plain body with a fenced code block is drawn the same way. Other tags are dropped, including `mx-reply`
- `m.call.invite` is one line, `incoming call (unsupported)`. Other `m.call.*` events are ignored

## Phase 3

- `m.room.encryption` marks the room. The status line and the room row show that it is encrypted. Sends in that room are `m.room.encrypted` (Megolm). Messages, reactions, and uploads take that path
- `/sync` to-device events and device lists are handled by the Olm machine. Olm itself is mautrix's pure-Go implementation (`goolm`), built with `-tags goolm` and `CGO_ENABLED=0`
- The Olm account is pickled with a random key stored in the state database (`nurimat.pickle`). It is not written to `config.toml`. Megolm sessions live in `crypto.db` beside `nurimat.db`, mode `0600`
- Set up recovery in the palette creates secret storage, uploads the cross-signing keys, and creates a megolm key backup (`POST /_matrix/client/v3/room_keys/version`). The recovery key is shown on the status line until Hide recovery key. Unlock recovery restores the cross-signing keys and the backup
- Room keys are withheld with `m.room_key.withheld` code `m.unverified` from devices below cross-signed trust-on-first-use
- A decrypted message from a device below that trust is shown with an `untrusted` prefix. The message is not hidden
- When the account's cross-signing master key differs from the first one stored, the status line says the cross-signing key changed
- SAS verification is emoji and decimal only. Verify user, Accept verification, SAS matches, and SAS differs are palette commands. QR is not offered
- `[features] encryption = false` skips the Olm machine. An encrypted room then refuses to send

## Phase 4

- `m.ignored_user_list` hides that person's messages and skips their unread count. The member line stays, with the suffix `ignored`. Ignore user and Unignore are palette commands
- Room account data `m.tag`: Favourite sorts above the rest of its band and is marked with a yellow diamond. Low priority sorts below and is prefixed `low`. Clear tag removes both. A room tagged `m.server_notice` stays in Group Chats and is prefixed `notice`
- `POST /_matrix/client/v3/search` searches the open room. Enter selects a hit that is already stored. Otherwise the status line says it is not in the local timeline
- `GET /_matrix/client/v3/devices`, `PUT /_matrix/client/v3/devices/{deviceId}`, and `DELETE /_matrix/client/v3/devices/{deviceId}` list, rename, and delete sessions. Interactive auth asks for the account password and does not store it. Deleting this session clears the access token and removes `crypto.db`
- `GET /_matrix/client/v3/login` shows Log in with SSO when a flow is `m.login.sso`. The browser returns to `127.0.0.1`, and `POST /_matrix/client/v3/login` uses `m.login.token`. The login token is not stored. Password login stays
- `GET /_matrix/client/v3/user/{userId}/mutual_rooms` lists shared rooms. Enter opens one
- `POST /_matrix/client/v3/rooms/{roomId}/report/{eventId}` reports the selected message. The message stays in the buffer

## Phase 5

- About in the palette reads `VERSION` and shows the name, version, `https://github.com/IMetZach/NuriMat`, and `GPL-3.0-or-later`
- `[keybindings.commands]` can bind any palette command. An empty value stays unbound
- An encrypted room and a favourite each show `◆`. Cyan is encryption. Yellow is a favourite. `low` and `notice` stay words. The status line still says encrypted
- React searches a curated Unicode list and image packs. Room state `m.room.image_pack` and `im.ponies.room_emotes`, account data `im.ponies.user_emotes`, and the room lists `m.image_pack.rooms` and `im.ponies.emote_rooms` supply the shortcodes. A sticker-only pack is skipped. A Unicode row sends the character. A pack row sends `:shortcode:`. The picture is not drawn
- Kick, ban, ignore, verify, and mutual rooms search joined members of the open room. Favourite still tags the room. Invite and a new direct message still ask for a user id

## URL grabber

- `[features] url_grabber` defaults to false. A room with no saved choice follows that. Toggle URL grabber writes an explicit on or off for the open room. A space cannot be toggled
- `http://` and `https://` links in `m.text`, `m.emote`, `m.notice`, and edits are appended to `<url grabber path>/<channel>.txt` when that room is grabbing. A URL already in the file is skipped. The directory is mode `0700` and each file is mode `0600`
- `[paths] url_grabber` is that directory. Empty uses `$HOME/NuriNet/NuriMat`. A leading `~` is the home directory
- Save message writes the selected message to `<messages path>/<event id>.txt`, replacing a previous save of that event. `[paths] messages` empty uses the URL grabber path. The file is mode `0600` and starts with the sender, room, event id, and time, then the message text
- The status line adds `url grabber on` for the open room when grabbing is on
- The quick switcher lists joined chats and omits space names. Channels inside a space stay listed

## Local MCP

MCP is local. It is not a Matrix endpoint.

- `nurimat` with no `--headless` is the terminal UI. It does not speak MCP, even when `[mcp] enabled` is true
- `nurimat --headless` with `[mcp] enabled = true` speaks MCP on stdin and stdout. Logs go to `nurimat.log` in the state directory
- `nurimat --headless` with MCP disabled exits non-zero. The reason is on stderr. Stdout stays empty
- `--config` and `-c` select the TOML file. The default is `~/.config/nurimat/config.toml`
- `[paths] state` and `[paths] cache` override the XDG state and cache directories. Empty keeps the XDG path. A second process for the same state directory exits and names that directory
- Tools: `status`, `list_rooms`, `list_messages`, `list_members`, `send_message`, `join_room`, `leave_room`, `login`. The login password is a tool argument and is not written to the TOML file

