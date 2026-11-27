# NuriMat Phase 4

This is the build order for the phase after encryption. The suite rules live in [nurimat.PLAN.md](nurimat.PLAN.md) and `../naming-bible.md`. Spaces are already in the left sidebar. This phase does not rebuild them.

**Done when:** an ignored user's messages stay out of the buffer, a room can be marked favourite or low priority, search in the open room jumps to a hit, the device list can rename and delete a session, SSO login finishes in the terminal when the homeserver offers it, and mutual rooms, reports, and server notices are reachable without a new layout.

Password login stays. The password is still never written to `config.toml`.

---

## What this phase includes

From the phase 4 checklist in the main plan. The spaces box is already done.

- Ignore list
- Room tags: favourite and low priority
- Server-side search in the open room
- Device list: rename and delete sessions
- SSO login when the homeserver advertises it
- Mutual rooms
- Content reports
- Server notices stay ordinary rooms in Group Chats

---

## Libraries

No new module. Use the mautrix client methods that already wrap these endpoints. Do not vendor-edit mautrix. Do not import gomuks. Build and test with `CGO_ENABLED=0` and `-tags goolm`.

One feature per file. Do not add `phase4.go`.

| File | Owns |
|------|------|
| `internal/matrix/ignore.go` | `m.ignored_user_list` |
| `internal/matrix/tags.go` | `m.favourite`, `m.lowpriority`, `m.server_notice` |
| `internal/matrix/search.go` | Room event search |
| `internal/matrix/devices.go` | Session list, rename, delete |
| `internal/matrix/sso.go` | SSO redirect and `m.login.token` |
| `internal/matrix/mutual.go` | Mutual rooms |
| `internal/matrix/report.go` | Event report |

---

## Build order

### 1. Ignore list

`m.ignored_user_list` arrives in account data and is stored locally. Palette **Ignore user** defaults to the sender of the selected message and can prompt for a user id. **Unignore** lists the ignored ids.

A timeline event from an ignored sender is not shown and does not add an unread badge. The member line stays, with the suffix `ignored`, so the person can be unignored. Redaction, edits, and reactions from that sender are dropped the same way.

`PUT /_matrix/client/v3/user/{userId}/account_data/m.ignored_user_list` writes the whole map. The password is not involved.

### 2. Room tags

Room account data `m.tag` is stored per room. Palette actions on the open room:

- **Favourite** sets `m.favourite`
- **Low priority** sets `m.lowpriority`
- **Clear tag** removes both

A room keeps the band it already has. Direct messages stay under Direct messages. Rooms outside a space stay under Group Chats. Channels stay in their space tree. Inside that band, favourite rooms sort above the rest and low-priority rooms sort below. The line is prefixed `fav` or `low`. A room with a real `m.room.name` keeps that name.

`PUT` and `DELETE` go to `/_matrix/client/v3/user/{userId}/rooms/{roomId}/tags/{tag}`.

### 3. Server notices

A room tagged `m.server_notice` stays in Group Chats. The line is prefixed `notice`. It is not a fourth band, and it is not hidden. No separate notices view.

### 4. Search

Palette **Search** prompts for a term and searches the open room.

`POST /_matrix/client/v3/search` with `search_categories.room_events.search_term` and a filter whose `rooms` list is only the open room. Results are an overlay. Enter selects that event in the buffer when it is already stored. If it is not stored, one `/messages` backfill is not enough to promise the hit; the overlay keeps the result body and the status says the event is not in the local timeline. Do not open a second chat buffer.

### 5. Devices

Palette **Devices** lists `GET /_matrix/client/v3/devices`. Each row is the display name and the device id. The current session is marked `this device`.

**Rename device** calls `PUT /_matrix/client/v3/devices/{deviceId}` with the new display name. **Delete device** calls `DELETE /_matrix/client/v3/devices/{deviceId}`. Both may return interactive auth. The prompt is the account password, used once for that request and not stored. Deleting the current device clears the access token and returns to the logged-out screen. It does not delete `crypto.db` until that logout path runs.

This list is the homeserver session list. It is not the cross-signing device trust view from phase 3.

### 6. SSO

`GET /_matrix/client/v3/login` decides. When a flow is `m.login.sso`, the logged-out palette offers **Log in with SSO** beside password login. The command is hidden when the server has no SSO flow.

Listen on `127.0.0.1` and an ephemeral port. The redirect URL is `http://127.0.0.1:<port>/callback`. The browser opens the homeserver URL `/_matrix/client/v3/login/sso/redirect?redirectUrl=...`. If the browser cannot start, the status line shows that URL. The callback reads `loginToken`, then `POST /_matrix/client/v3/login` with type `m.login.token`. The access token and `device_id` are stored the same way as a password login. The login token is not stored.

Do not add an OIDC dependency. A server that only offers `m.login.sso` is enough for this phase.

### 7. Mutual rooms and reports

**Mutual rooms** prompts for a user id and calls `GET /_matrix/client/v3/user/{userId}/mutual_rooms` through mautrix, which also knows the unstable flag. The overlay lists those rooms by the same label the sidebar uses. Enter opens one.

**Report message** uses the selected event. The prompt is a reason. `POST /_matrix/client/v3/rooms/{roomId}/report/{eventId}` sends it. The status line says the report was sent. The message stays in the buffer. NuriMat does not score it or hide it.

---

## Palette

Register only the actions above, in categories Room, Messages, and Account. Hide an action when it cannot run: search and tags need an open room, report and ignore-from-selection need a selected message, SSO needs an SSO login flow and no access token, device actions need a login.

`Ctrl+K` is unchanged. It still jumps to joined rooms and does not run these commands.

---

## Schema

Keep using `nurimat.db`. Add only what these features read back:

- Ignored user ids, from `m.ignored_user_list`
- Per-room tag and order, from `m.tag`

Do not put the SSO login token or the account password in the database or in `config.toml`. A new column clears the sync token once, on the launch that adds it, using the same rule as earlier migrations.

---

## Docs and check

- `docs/spec.md` gains a Phase 4 section for the endpoints above. Spaces stay described where they already are.
- README states the new palette actions in one or two sentences.
- `AGENTS.md` lists the new feature files.
- `go test ./...` with `CGO_ENABLED=0` and `-tags goolm` covers: an ignored sender dropped from the visible timeline, favourite sorting above an untagged room and low priority below, a server-notice room staying in the group band, the search request limited to one room, and the SSO redirect URL containing the local callback.
- A live homeserver is not required for those tests. Say so when they pass. SSO, search, and device deletion still need a real server before they are called done by hand.

---

## Explicitly later

Do not build these while finishing phase 4:

- `VERSION`, `CHANGELOG.md`, and the About overlay from naming-bible section 10
- Push notifications, guest access, OpenID userinfo, third-party invites
- Server administration and moderation policy lists
- A second chat buffer for search results
- QR verification, or a full OIDC client
- Rebuilding the space tree or removing Group Chats
