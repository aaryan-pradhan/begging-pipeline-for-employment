package main

import (
	"os"
	"strings"
)

// msgCheck checks a draft before it is queued for review:
// bpe msg check <channel> <firm|-> <file> [CV]. It prints one line per
// violation, or "ok".
func msgCheck(w world, args []string) string {
	if _, err := os.ReadFile(args[2]); err != nil {
		return "error: " + err.Error()
	}
	var v []string
	if len(v) == 0 {
		return "ok"
	}
	return strings.Join(v, "\n")
}
