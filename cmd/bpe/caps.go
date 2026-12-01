package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/aaryan-pradhan/begging-pipeline-for-employment/store"
)

// limitNames and limitDefaults are the daily limits, in the order caps
// prints them, and their values until the student sets one.
var (
	limitNames    = []string{"firms", "invite", "dm", "email"}
	limitDefaults = map[string]int{"firms": 20, "invite": 20, "dm": 40, "email": 15}
)

// caps is bpe caps: today's use of each daily limit, after setting one
// when given a name and a number.
func caps(w world, args []string) string {
	if err := needProfile(w.Profile); err != nil {
		return "error: " + err.Error()
	}
	db := filepath.Join(w.Profile, "bpe.db")
	saved := ""
	if len(args) == 2 {
		if !slices.Contains(limitNames, args[0]) {
			return "error: no limit " + args[0] + "; want firms, invite, dm or email"
		}
		n, err := strconv.Atoi(args[1])
		if err != nil || n < 0 {
			return "error: a limit is a whole number, 0 or more"
		}
		if err := store.SetLimit(db, args[0], n); err != nil {
			return "error: " + err.Error()
		}
		saved = backup(w.Profile, "Set "+args[0]+" limit to "+args[1], "bpe.db")
	}
	used, limit, err := limitsUsed(w, db)
	if err != nil {
		return "error: " + err.Error()
	}
	var out []string
	for _, name := range limitNames {
		out = append(out, fmt.Sprintf("%s %d/%d", name, used[name], limit[name]))
	}
	return strings.Join(out, "\n") + saved
}

// limitsUsed is today's use of each daily limit, and each limit.
func limitsUsed(w world, db string) (used, limit map[string]int, err error) {
	if used, err = store.Used(db, w.Now().Format(time.DateOnly)); err != nil {
		return nil, nil, err
	}
	if limit, err = store.Limits(db); err != nil {
		return nil, nil, err
	}
	for name, n := range limitDefaults {
		if _, ok := limit[name]; !ok {
			limit[name] = n
		}
	}
	return used, limit, nil
}
