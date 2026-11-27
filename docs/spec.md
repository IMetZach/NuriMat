# NuriMat phase 0

NuriMat speaks only the Client-Server API in this phase. Later phases extend this list. The build order is [PHASE-0.md](../PHASE-0.md).

## Discovery and session

- `GET https://<server>/.well-known/matrix/client` when the homeserver is a name, or when a configured URL's host publishes one
- `GET /_matrix/client/versions`
- `POST /_matrix/client/v3/login` with `m.login.password`
- `GET /_matrix/client/v3/account/whoami` when an access token is already stored

The password is prompted in the terminal. The access token and `device_id` are stored in the state database, not in `config.toml`. A later login sends the stored `device_id` so the homeserver reuses that device.

## Sync and rooms

- `GET /_matrix/client/v3/sync` with a filter: timeline limit 30, account data included, room members not lazy-loaded
- The `next_batch` token is stored and sent as `since` on the next run
- `m.room.name`, then `m.room.canonical_alias`, then the room id
- `m.room.member` for display names and the member sidebar
- `m.direct` account data. Rooms in that map are direct messages. Every other joined room is a group chat until it is known to sit inside a space
- `m.room.create` with `type: m.space` marks a space
- `m.space.child` and `m.space.parent` build the space tree. Joined channels and subspaces are listed under that space, not in the group-chat band
- `POST /_matrix/client/v3/join/{roomIdOrAlias}`

## Messages

- `PUT /_matrix/client/v3/rooms/{roomId}/send/m.room.message/{txnId}` for `m.text`, `m.emote`, and `m.notice`
- A composer line starting with `/me ` is `m.emote` without that prefix. `/notice ` is `m.notice`
- `m.room.encrypted` is stored and shown as `[encrypted]`. It is not decrypted here

## Phase 1

- `POST /_matrix/client/v3/createRoom` for a normal room (`private_chat`) and for a direct chat (`is_direct`, invite, preset `trusted_private_chat`)
- `PUT /_matrix/client/v3/user/{userId}/account_data/m.direct` after creating a direct chat. The stored `m.direct` map is read first so the new room is added to it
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

