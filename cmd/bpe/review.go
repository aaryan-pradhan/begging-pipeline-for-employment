package main

import (
	"cmp"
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
	case "day": // what the student dropped and changed: the evidence for lessons
		day := w.Now().Format(time.DateOnly)
		if len(args) > 1 {
			day = args[1]
		}
		rs, err := store.HandledReviews(db, day)
		if err != nil {
			return "error: " + err.Error()
		}
		var out []string
		one := func(s string) string { return strings.Join(strings.Fields(s), " ") }
		for _, r := range rs {
			out = append(out, fmt.Sprintf("[%d] %s", r.ID, dots(r.Status, r.Person, r.Firm, r.Channel)))
			if d, t := one(r.Draft), one(r.Text); d != t {
				out = append(out, "    draft: "+d, "    final: "+t)
			} else {
				out = append(out, "    text: "+t)
			}
		}
		if out == nil {
			return "0"
		}
		return strings.Join(out, "\n")
	case "sent", "failed": // a send no plug-in records, like a form the student submitted
		r, msg := approved(db, args[1], "")
		if msg != "" {
			return msg
		}
		result := args[0]
		if why := strings.Join(args[2:], " "); why != "" {
			result += ": " + why
		}
		if err := store.LogSend(db, args[0], store.Send{ReviewID: r.ID, Channel: r.Channel, Firm: r.Firm, Text: r.Text, Result: result,
			At: w.Now().Format(time.DateTime)}); err != nil {
			return "error: " + err.Error()
		}
		return "review " + args[1] + " " + args[0] + backup(w.Profile, "Log review "+args[1]+" "+args[0], "bpe.db")
	case "approve", "drop", "edit": // fail closed: only these words change a pending row
	default:
		return "error: no review command " + args[0]
	}
	status, text := map[string]string{"approve": "approved", "drop": "dropped", "edit": "pending"}[args[0]], ""
	ids := args[1:]
	if args[0] == "edit" {
		b, err := os.ReadFile(args[2])
		if err != nil {
			return "error: " + err.Error()
		}
		ids, text = args[1:2], string(b)
	}
	var out []string
	for _, i := range ids {
		r, msg := reviewIn(db, i)
		if msg == "" && r.Status != "pending" {
			msg = "error: review " + i + " is " + r.Status
		}
		if msg == "" && text != "" {
			check := []string{r.Channel, cmp.Or(r.Firm, "-"), args[2]}
			if r.CV != "" {
				check = append(check, r.CV)
			}
			if v := msgCheck(w, check); v != "ok" { // the student's own words pass the same checks
				msg = errorLines(v)
			}
		}
		if msg == "" {
			if err := store.SetReview(db, r.ID, status, text, w.Now().Format(time.DateTime)); err != nil {
				msg = "error: " + err.Error()
			} else if msg = "review " + i + " " + status; text != "" {
				msg += " (edited)"
			}
		}
		out = append(out, msg)
	}
	return strings.Join(out, "\n") + backup(w.Profile, strings.ToUpper(args[0][:1])+args[0][1:]+" review "+strings.Join(ids, " "), "bpe.db")
}

// reviewIn is review i from the database at db, or an error line.
func reviewIn(db, i string) (store.Review, string) {
	id, err := strconv.Atoi(i)
	if err != nil {
		return store.Review{}, "error: no review " + i
	}
	r, ok, err := store.ReviewByID(db, id)
	if err != nil {
		return r, "error: " + err.Error()
	}
	if !ok {
		return r, "error: no review " + i
	}
	return r, ""
}

// approved is review i when it is approved, and on channel unless channel
// is "", or else an error line: the gate before every send.
func approved(db, i, channel string) (store.Review, string) {
	r, msg := reviewIn(db, i)
	switch {
	case msg != "":
	case r.Status != "approved":
		msg = "error: review " + i + " is " + r.Status + ", not approved"
	case channel != "" && r.Channel != channel:
		msg = "error: review " + i + " is " + r.Channel + ", not " + channel
	}
	return r, msg
}

// reviewArity says whether the words after "review" are the right number
// for its subcommand. An unknown one is review's to refuse.
func reviewArity(a []string) bool {
	if len(a) == 0 {
		return true
	}
	switch a[0] {
	case "add":
		return len(a) == 7
	case "edit":
		return len(a) == 3
	case "approve", "drop", "sent", "failed":
		return len(a) >= 2
	case "day":
		return len(a) <= 2
	}
	return true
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
