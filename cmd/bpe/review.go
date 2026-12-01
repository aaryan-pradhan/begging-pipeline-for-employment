package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aaryan-pradhan/begging-pipeline-for-employment/store"
)

// review is the human checkpoint before any send: bpe review add, approve,
// drop, edit, sent, failed and day, or with no words the pending list.
func review(w world, args []string) string {
	if err := needProfile(w.Profile); err != nil {
		return "error: " + err.Error()
	}
	db := filepath.Join(w.Profile, "bpe.db")
	if len(args) == 0 {
		rs, err := store.Reviews(db, "pending")
		if err != nil {
			return "error: " + err.Error()
		}
		var items []string
		for _, r := range rs {
			items = append(items, fmt.Sprintf("[%d] %s\n    why: %s\n\n%s", r.ID, dots(r.Person, r.Firm, r.Channel, r.CV), r.Why, wrap(r.Text)))
		}
		if items == nil {
			return "0"
		}
		return strings.Join(items, "\n\n")
	}
	switch args[0] {
	case "add": // <channel> <firm|-> <who> <CV|-> <why> <file>
		channel, firm, who, cv, why, file := args[1], args[2], args[3], args[4], args[5], args[6]
		check := []string{channel, firm, file}
		if cv != "-" {
			check = append(check, cv)
		}
		if v := msgCheck(w, check); v != "ok" {
			return errorLines(v)
		}
		b, err := os.ReadFile(file)
		if err != nil {
			return "error: " + err.Error()
		}
		id, err := store.AddReview(db, store.Review{Channel: channel, Firm: dash(firm), Person: who, CV: dash(cv), Why: why,
			Text: string(b), Created: w.Now().Format(time.DateTime)})
		if err != nil {
			return "error: " + err.Error()
		}
		return "review " + strconv.Itoa(id) + " pending" + backup(w.Profile, "Queue review "+strconv.Itoa(id), "bpe.db")
	}
	return "error: no review command " + args[0]
}

// dash is "" for "-", the word for "none".
func dash(s string) string {
	if s == "-" {
		return ""
	}
	return s
}

// errorLines prefixes each line of v with "error: ", once.
func errorLines(v string) string {
	lines := strings.Split(v, "\n")
	for i, l := range lines {
		if !strings.HasPrefix(l, "error: ") {
			lines[i] = "error: " + l
		}
	}
	return strings.Join(lines, "\n")
}

// dots joins the parts that are set with " · ".
func dots(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(p string) bool { return p == "" }), " · ")
}

// wrap wraps each line of text at 80 columns, word by word; a word longer
// than 80, like a URL, stays whole on a line of its own.
func wrap(text string) string {
	var out []string
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		cur := ""
		for _, word := range strings.Fields(line) {
			if cur != "" && utf8.RuneCountInString(cur)+1+utf8.RuneCountInString(word) > 80 {
				out = append(out, cur)
				cur = ""
			}
			if cur != "" {
				cur += " "
			}
			cur += word
		}
		out = append(out, cur)
	}
	return strings.Join(out, "\n")
}
