# Phase 5 — About, keys, marks, and pickers

Build order. Check the matching box in [nurimat.PLAN.md](nurimat.PLAN.md) when the item lands.

1. `VERSION` is `26.11`. The binary reads that file from beside itself, then the working directory, then the parent. `make build` copies it to `bin/VERSION`. About is a palette overlay with the name, that version, `https://gitlab.com/nurinet/nurimat`, and `GPL-3.0-or-later`.
2. `CHANGELOG.md` starts at `26.11`. New user-visible work is added there in the same change.
3. `[keybindings.commands]` lists every palette command. Empty means unbound. A chord with `+` works while typing. A plain key works only from the room list. Help lists the chords that are set.
4. The sidebar and the room title use `◆` for encryption (cyan) and favourite (yellow). `low` and `notice` stay words. The status line still says `encrypted`.
5. React opens a filtered list. Unicode rows come from the curated catalog. Custom rows come from `m.room.image_pack`, `im.ponies.room_emotes`, `im.ponies.user_emotes`, and the rooms in `m.image_pack.rooms` / `im.ponies.emote_rooms`. Sticker-only packs are skipped. A Unicode row sends the character. A pack row sends `:shortcode:`. The first time the `image_packs` table is created, the sync token is cleared once.
6. Kick, ban, ignore, verify, and mutual rooms search joined members of the open room, excluding this account. Favourite stays a room tag. Invite and new direct message stay a typed user id. Unignore stays the ignored list.
