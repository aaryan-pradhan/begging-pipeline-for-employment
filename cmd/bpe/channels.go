package main

import (
	"maps"
	"slices"
	"strings"
)

// plugins is every send plug-in, by channel: bpe send <channel> <id>
// [--dry-run] sends approved review id, or with --dry-run shows what it
// would send. Each one needs cmd/bpe/channel_<name>_test.go; bpe check
// says so.
var plugins = map[string]func(w world, id string, dry bool) string{
	"email": sendEmail,
}

// send is bpe send.
func send(w world, args []string) string {
	plug, ok := plugins[args[0]]
	if !ok {
		return "error: no send for channel " + args[0] + "; want " + strings.Join(slices.Sorted(maps.Keys(plugins)), ", ")
	}
	return plug(w, args[1], len(args) == 3)
}
