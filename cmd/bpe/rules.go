package main

import (
	"fmt"
	"maps"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The kinds of entry a mail-rules.md section holds.
const (
	phrases  = iota // matched anywhere in the text, ignoring case
	senders         // whole parts of the sender's address, between @ and dots
	patterns        // RE2 regular expressions, ignoring case
)

// ruleSections are the sections of profile/mail-rules.md and the kind of
// entry each holds.
var ruleSections = map[string]int{
	"bounce": patterns, "linkedin senders": senders, "linkedin messages": phrases, "placement senders": phrases,
	"placement noise subjects": patterns, "job alert subjects": patterns, "noise senders": senders, "noise subjects": patterns,
	"rejection": patterns, "conditional clauses": patterns, "not rejection subjects": phrases, "offer": phrases,
	"reply subjects": patterns, "done subjects": phrases, "test subjects": patterns, "not test subjects": phrases,
	"ack subjects": phrases, "progress": phrases, "ack": phrases, "noise phrases": phrases, "robot senders": patterns,
}

// mailRules is profile/mail-rules.md: the data the classifier runs on.
// A section left out has no entries.
type mailRules struct {
	list map[string][]string       // phrases and senders, in lower case
	re   map[string]*regexp.Regexp // each pattern section, its entries joined
}

// loadMailRules reads profile/mail-rules.md: "## <section>" headings, each
// followed by "- <entry>" lines. Other lines are notes.
func loadMailRules(profile string) (*mailRules, error) {
	b, err := readProfileFile(profile, "mail-rules.md")
	if err != nil {
		return nil, err
	}
	r, pats, sec := &mailRules{list: map[string][]string{}, re: map[string]*regexp.Regexp{}}, map[string][]string{}, ""
	for i, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if h, ok := strings.CutPrefix(line, "## "); ok {
			sec = strings.ToLower(strings.TrimSpace(h))
			if _, ok := ruleSections[sec]; !ok {
				return nil, fmt.Errorf("mail-rules.md line %d: no section %q; the sections are %s",
					i+1, sec, strings.Join(slices.Sorted(maps.Keys(ruleSections)), ", "))
			}
			continue
		}
		e, ok := strings.CutPrefix(line, "- ")
		if e = strings.TrimSpace(e); !ok || sec == "" || e == "" {
			continue
		}
		if ruleSections[sec] == patterns {
			if _, err := regexp.Compile(e); err != nil {
				return nil, fmt.Errorf("mail-rules.md line %d: %v", i+1, err)
			}
			pats[sec] = append(pats[sec], e)
		} else {
			r.list[sec] = append(r.list[sec], strings.ToLower(e))
		}
	}
	for sec, ps := range pats {
		r.re[sec] = regexp.MustCompile("(?i)(?:" + strings.Join(ps, ")|(?:") + ")")
	}
	return r, nil
}

// has reports whether text holds one of a phrase section's phrases.
func (r *mailRules) has(sec, text string) bool {
	return slices.ContainsFunc(r.list[sec], func(p string) bool { return strings.Contains(text, p) })
}

// is reports whether one of a pattern section's patterns matches text.
func (r *mailRules) is(sec, text string) bool { return r.re[sec] != nil && r.re[sec].MatchString(text) }

// from reports whether one of a sender section's entries is a whole part
// of the address: axis matches statements@axis.bank.example.com, not praxis.example.com.
func (r *mailRules) from(sec, addr string) bool {
	for _, e := range r.list[sec] {
		for i := 0; ; {
			j := strings.Index(addr[i:], e)
			if j < 0 {
				break
			}
			j += i
			k := j + len(e)
			if (j == 0 || addr[j-1] == '@' || addr[j-1] == '.') && (k == len(addr) || addr[k] == '.' || addr[k] == '@') {
				return true
			}
			i = j + 1
		}
	}
	return false
}

// address is the bare address of a From line, in lower case.
func address(sender string) string {
	if a, err := mail.ParseAddress(sender); err == nil {
		return strings.ToLower(a.Address)
	}
	return strings.ToLower(sender)
}

const bodyHead, bodyFoot = 1000, 500 // judgement phrases sit near a mail's start; "unsubscribe" sits in its footer

// classify sorts one mail into its class. It is pure: me are the
// student's own addresses, and known says the sender is a firm already in
// the store, which no noise rule ever drops (a mis-sort lands in pending).
func classify(r *mailRules, me []string, known bool, sender, subject, body string) string {
	s := strings.ToLower(sender)
	subject = strings.ReplaceAll(subject, "’", "'")
	runes := []rune(strings.ReplaceAll(body, "’", "'"))
	if len(runes) > bodyHead+5+bodyFoot {
		runes = slices.Concat(runes[:bodyHead], []rune(" ... "), runes[len(runes)-bodyFoot:])
	}
	body = strings.ToLower(string(runes))
	head := " " + strings.ToLower(subject) + " "
	text := head + string([]rune(body)[:min(bodyHead, len([]rune(body)))]) + " "
	plain := text
	if re := r.re["conditional clauses"]; re != nil {
		plain = re.ReplaceAllString(text, " ")
	}
	testSubject := head
	for _, p := range r.list["not test subjects"] {
		testSubject = strings.ReplaceAll(testSubject, p, " ")
	}
	addr, robot := address(sender), r.is("robot senders", s)
	switch {
	case slices.ContainsFunc(me, func(a string) bool { return a != "" && strings.Contains(s, strings.ToLower(a)) }):
		return "sent"
	case r.is("bounce", sender) || r.is("bounce", subject):
		return "bounce"
	case r.from("linkedin senders", addr):
		if r.has("linkedin messages", s+" "+head) {
			return "linkedin"
		}
		return "noise"
	case r.has("placement senders", s):
		if r.is("placement noise subjects", subject) {
			return "noise"
		}
		return "placecom"
	case r.is("job alert subjects", subject): // even from a known firm
		return "noise"
	case !known && (r.from("noise senders", addr) || r.is("noise subjects", subject)):
		return "noise"
	case r.is("rejection", plain) && !r.has("not rejection subjects", head):
		return "rejection"
	case r.has("offer", text):
		return "offer"
	case r.is("reply subjects", subject) && !robot && !r.has("ack", text): // a person wrote back
		return "human-asks"
	case r.has("done subjects", head):
		return "ack"
	case r.is("test subjects", testSubject):
		return "progress"
	case r.has("ack subjects", head):
		return "ack"
	case r.has("progress", plain):
		return "progress"
	case r.has("ack", text):
		return "ack"
	case !known && (r.has("noise phrases", body) || robot):
		return "noise"
	}
	return "human-asks"
}

var nonWord = regexp.MustCompile(`\W`)

// firmOf is the one logged firm a mail names, else "": a firm whose name
// is a whole word, in its logged casing, in the sender or subject, or
// whose name without punctuation is a label of the sender's domain. A
// hit inside another hit is dropped (Goldman Sachs inside Goldman Sachs
// AM), and two distinct firms name none: never a guess.
func firmOf(firms []string, sender, subject string) string {
	addr := address(sender)
	var labels []string
	if at := strings.LastIndex(addr, "@"); at >= 0 {
		labels = strings.Split(addr[at+1:], ".")
		labels = labels[:len(labels)-1] // the top-level domain names no firm
	}
	text := sender + " " + subject
	var hits []string
	for _, f := range firms {
		bare := strings.ToLower(nonWord.ReplaceAllString(f, ""))
		if bare != "" && (wholeWord(text, f) || slices.Contains(labels, bare)) {
			hits = append(hits, f)
		}
	}
	hits = slices.DeleteFunc(slices.Clone(hits), func(f string) bool {
		return slices.ContainsFunc(hits, func(g string) bool { return g != f && strings.Contains(g, f) })
	})
	if len(hits) == 1 {
		return hits[0]
	}
	return ""
}

// wholeWord reports whether word appears in text with no letter, digit or
// _ on either side.
func wholeWord(text, word string) bool {
	isWord := func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
	for i := 0; ; {
		j := strings.Index(text[i:], word)
		if j < 0 {
			return false
		}
		j += i
		before, _ := utf8.DecodeLastRuneInString(text[:j])
		after, _ := utf8.DecodeRuneInString(text[j+len(word):])
		if !isWord(before) && !isWord(after) {
			return true
		}
		i = j + 1
	}
}
