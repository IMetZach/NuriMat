# Phase 6 — Coverage

Build order for the work still open on the checklist. Phases 0–5 are in the client. The URL grabber and the quick switcher that skips spaces are in the client too. This phase does not add a new Matrix feature.

**Done when:** `docs/spec.md` describes what this binary speaks today, the README has a short Supported spec section, the four text behaviors below are asserted by a unit test, an integration test stays skipped unless asked for, and `internal/config` and `internal/ui` do not grow nurimat-only types.

No new dependency. Do not vendor-edit mautrix. Do not import gomuks. Password stays out of `config.toml`. Build and test with `CGO_ENABLED=0` and `-tags goolm`.

## Spec

[docs/spec.md](docs/spec.md) still opens as a phase 0 list. Rewrite the top so a reader can see the current client. Keep the endpoint notes that are already true. Add a module table for the CLI profile: instant messaging, direct messages, presence, receipts, typing, history visibility, room upgrades, encryption, spaces, ignore, tags, search, devices, SSO, mutual rooms, reports, and the URL grabber. Mark push, guests, OpenID, third-party invites, and policy lists as out of scope, matching section 4.5 of the main plan.

## README

Add a **Supported spec** section. A short list of those modules, then a link to `docs/spec.md`. Do not copy every endpoint into the README.

## Tests already present

Do not duplicate these. They already assert the behavior:

- Rendering: `TestRenderLine` in `internal/matrix/messages_test.go`
- Edits and replies: `TestSyncEditsRepliesThreadsReactions` and `TestQuoteAndHTML` in `internal/matrix/phase2_test.go`
- Redaction: the sync test in `internal/matrix/phase1_test.go` expects the body `[redacted]`

If one of those four is no longer asserted, add the missing assertion in the existing file. Do not add a second copy of a test that already passes.

## Integration

Add one test, skipped unless `NURIMAT_INTEGRATION=1`. When that variable is set, also require `NURIMAT_HOMESERVER`, `NURIMAT_USER`, and `NURIMAT_PASSWORD`. The test logs in, syncs once, and sends one `m.text`. `go test ./...` without the variable does not call a homeserver and does not fail. The password is an environment variable, never a file in the repo.

## Shared packages

Leave `internal/config` and `internal/ui` able to move into a later `nuri` module. Do not create that module. Do not put Matrix client calls, the command list, or the Bubble Tea model into those two packages. A nurimat-only helper that landed there moves next to the code that uses it.

## Not in this phase

- Push notifications, guest access, OpenID, third-party invites, server administration, policy lists
- QR verification, or a full OIDC client
- Drawing image-pack bitmaps
- Removing Group Chats or rebuilding the space tree
