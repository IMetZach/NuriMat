// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"sort"
	"strings"

	"github.com/IMetZach/NuriMat/internal/storage"
)

// EmojiChoice is one row in the reaction search.
type EmojiChoice struct {
	Label string
	Key   string
}

// EmojiChoices lists custom emoji for the open room and enabled packs, then Unicode.
// An empty query returns the whole curated catalog. A query keeps rows whose name,
// shortcode, or character contains it.
func EmojiChoices(images []storage.PackImage, roomID string, enabled []storage.EmoteRoom, query string) []EmojiChoice {
	query = strings.TrimSpace(query)
	var out []EmojiChoice
	seen := map[string]bool{}
	for _, image := range orderedPacks(images, roomID, enabled) {
		key := reactionKey(image.Shortcode)
		if key == "" || seen[key] {
			continue
		}
		label := key
		if body := strings.TrimSpace(image.Body); body != "" && !strings.EqualFold(body, image.Shortcode) {
			label += "  " + body
		}
		if query != "" && !containsFold(image.Shortcode, query) && !containsFold(image.Body, query) && !containsFold(key, query) {
			continue
		}
		seen[key] = true
		out = append(out, EmojiChoice{Label: label, Key: key})
	}
	q := strings.ToLower(query)
	for _, emoji := range unicodeEmoji {
		if query != "" && !strings.Contains(strings.ToLower(emoji.Name), q) && !strings.Contains(emoji.Char, query) {
			continue
		}
		out = append(out, EmojiChoice{Label: emoji.Char + "  " + emoji.Name, Key: emoji.Char})
	}
	return out
}

func reactionKey(shortcode string) string {
	shortcode = strings.TrimSpace(shortcode)
	shortcode = strings.Trim(shortcode, ":")
	if shortcode == "" {
		return ""
	}
	return ":" + shortcode + ":"
}

func containsFold(s, query string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(query))
}

func orderedPacks(images []storage.PackImage, roomID string, enabled []storage.EmoteRoom) []storage.PackImage {
	allow := map[string]bool{}
	for _, room := range enabled {
		allow[room.RoomID+"\x00"+room.StateKey] = true
	}
	var open, personal, extra []storage.PackImage
	for _, image := range images {
		switch {
		case roomID != "" && image.RoomID == roomID:
			open = append(open, image)
		case image.RoomID == "":
			personal = append(personal, image)
		case allow[image.RoomID+"\x00"+image.StateKey]:
			extra = append(extra, image)
		}
	}
	sortPacks(open)
	sortPacks(personal)
	sortPacks(extra)
	out := make([]storage.PackImage, 0, len(open)+len(personal)+len(extra))
	out = append(out, open...)
	out = append(out, personal...)
	out = append(out, extra...)
	return out
}

func sortPacks(images []storage.PackImage) {
	sort.Slice(images, func(i, j int) bool {
		if images[i].Shortcode != images[j].Shortcode {
			return images[i].Shortcode < images[j].Shortcode
		}
		return images[i].StateKey < images[j].StateKey
	})
}

type namedEmoji struct {
	Char string
	Name string
}

// unicodeEmoji is a curated reaction catalog. It is not the whole Unicode set.
var unicodeEmoji = []namedEmoji{
	{"👍", "thumbs up"},
	{"👎", "thumbs down"},
	{"❤️", "heart"},
	{"😂", "joy"},
	{"😅", "sweat smile"},
	{"😊", "smile"},
	{"🙂", "slight smile"},
	{"😉", "wink"},
	{"😍", "heart eyes"},
	{"😘", "kiss"},
	{"😎", "sunglasses"},
	{"🤔", "thinking"},
	{"🫡", "salute"},
	{"😮", "open mouth"},
	{"😢", "cry"},
	{"😭", "sob"},
	{"😡", "rage"},
	{"🤯", "exploding head"},
	{"😴", "sleeping"},
	{"🤗", "hug"},
	{"👏", "clap"},
	{"🙏", "pray"},
	{"👌", "ok hand"},
	{"✌️", "victory"},
	{"🤞", "fingers crossed"},
	{"🤝", "handshake"},
	{"👀", "eyes"},
	{"🔥", "fire"},
	{"✨", "sparkles"},
	{"⭐", "star"},
	{"💯", "hundred"},
	{"🎉", "party"},
	{"🎊", "confetti"},
	{"✅", "check"},
	{"❌", "cross"},
	{"⚠️", "warning"},
	{"❗", "exclamation"},
	{"❓", "question"},
	{"💬", "speech"},
	{"💡", "idea"},
	{"📌", "pin"},
	{"🚀", "rocket"},
	{"🎯", "target"},
	{"🐛", "bug"},
	{"💔", "broken heart"},
	{"💜", "purple heart"},
	{"💙", "blue heart"},
	{"💚", "green heart"},
	{"💛", "yellow heart"},
	{"🖤", "black heart"},
	{"🤍", "white heart"},
	{"😀", "grin"},
	{"😁", "beaming"},
	{"😆", "laugh"},
	{"🤣", "rofl"},
	{"😇", "halo"},
	{"🥰", "smiling hearts"},
	{"😗", "kissing"},
	{"😋", "yum"},
	{"😜", "wink tongue"},
	{"🤪", "zany"},
	{"🤓", "nerd"},
	{"😕", "confused"},
	{"🙁", "frown"},
	{"😬", "grimace"},
	{"🙄", "eye roll"},
	{"😳", "flushed"},
	{"🥺", "pleading"},
	{"😱", "scream"},
	{"😤", "triumph"},
	{"🤢", "nauseated"},
	{"🤮", "vomit"},
	{"🤧", "sneeze"},
	{"🤠", "cowboy"},
	{"🤡", "clown"},
	{"👻", "ghost"},
	{"💀", "skull"},
	{"🤖", "robot"},
	{"👋", "wave"},
	{"🖐️", "hand"},
	{"✋", "raised hand"},
	{"👊", "fist"},
	{"✊", "raised fist"},
	{"💪", "muscle"},
	{"🫶", "heart hands"},
	{"🧠", "brain"},
	{"📝", "memo"},
	{"📅", "calendar"},
	{"⏰", "alarm"},
	{"🔗", "link"},
	{"🔒", "lock"},
	{"🔓", "unlock"},
	{"🔑", "key"},
	{"📦", "package"},
	{"🧪", "test tube"},
	{"🛠️", "tools"},
	{"⚙️", "gear"},
	{"💻", "laptop"},
	{"📱", "phone"},
	{"📧", "email"},
	{"🎵", "music"},
	{"📷", "camera"},
	{"🌈", "rainbow"},
	{"☀️", "sun"},
	{"🌙", "moon"},
	{"⚡", "zap"},
	{"❄️", "snowflake"},
	{"☕", "coffee"},
	{"🍕", "pizza"},
	{"🍺", "beer"},
	{"🎂", "cake"},
	{"🎁", "gift"},
	{"🏆", "trophy"},
	{"🚩", "flag"},
	{"♻️", "recycle"},
	{"➕", "plus"},
	{"➖", "minus"},
}
