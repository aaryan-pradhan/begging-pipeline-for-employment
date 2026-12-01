package main

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

// maxWords caps a message's words by channel: short DMs get the most replies.
// An invite's note is capped in characters instead: an intro only, under
// LinkedIn's hard cap of 300.
var maxWords = map[string]int{"email": 100, "dm": 50, "inmail": 50}

const maxInviteChars = 200

// msgCheck checks a draft before it is queued for review:
// bpe msg check <channel> <firm|-> <file> [CV]. It prints one line per
// violation, or "ok".
func msgCheck(w world, args []string) string {
	channel := args[0]
	b, err := os.ReadFile(args[2])
	if err != nil {
		return "error: " + err.Error()
	}
	text := strings.TrimSpace(string(b))
	body := text
	if channel == "email" && strings.HasPrefix(text, "Subject:") {
		_, body, _ = strings.Cut(text, "\n")
	}
	var v []string
	if n := len(strings.Fields(body)); maxWords[channel] > 0 && n > maxWords[channel] {
		v = append(v, fmt.Sprintf("%d words > %d for %s", n, maxWords[channel], channel))
	}
	if n := utf8.RuneCountInString(text); channel == "invite" && n > maxInviteChars {
		v = append(v, fmt.Sprintf("%d chars > %d for invite", n, maxInviteChars))
	}
	if len(v) == 0 {
		return "ok"
	}
	return strings.Join(v, "\n")
}
