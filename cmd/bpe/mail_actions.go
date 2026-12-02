package main

import (
	"cmp"
	"maps"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/aaryan-pradhan/begging-pipeline-for-employment/store"
)

// act updates the tracker after a poll stores new mail m: a rejection
// closes the application it is about, a bounce the cold email, and a
// dated test or interview becomes an event.
func (srt *sorter) act(db string, m store.Message) error {
	switch {
	case m.Class == "rejection" && m.Firm != "":
		return srt.closeRejected(db, m)
	case m.Class == "bounce":
		return srt.closeBounced(db, m)
	case m.Class == "progress" && m.Firm != "" && m.Start != "":
		kind := "TEST"
		if strings.Contains(strings.ToLower(m.Subject), "interview") {
			kind = "INTERVIEW"
		}
		return store.AddEvent(db, store.Event{Kind: kind, Company: m.Firm, Start: m.Start, What: m.Subject})
	}
	return nil
}

var emailAddress = regexp.MustCompile(`[\w.+-]+@[\w-]+(?:\.[\w-]+)+`)

// closeBounced closes the open cold email to each address bounce m names:
// as "email bounced" the first time at its firm, which allows one retry,
// and as "founders on LinkedIn" the second, naming the firm on the mail.
func (srt *sorter) closeBounced(db string, m store.Message) error {
	var fs *firmSets
	for _, addr := range slices.Compact(slices.Sorted(slices.Values(emailAddress.FindAllString(strings.ToLower(m.Subject+" "+m.Snippet), -1)))) {
		apps, err := store.Applications(db)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(apps, func(a store.Application) bool {
			return a.Channel == "off" && a.Status == "submitted" && strings.EqualFold(a.URL, "mailto:"+addr)
		})
		if i < 0 {
			continue
		}
		if fs == nil {
			s, err := loadFirmSets(srt.w)
			if err != nil {
				return err
			}
			fs = &s
		}
		cold := apps[i]
		again := slices.ContainsFunc(apps, func(a store.Application) bool { return a.Note == "email bounced" && fs.same(a.Firm, cold.Firm) })
		note := "email bounced"
		if again {
			note = "founders on LinkedIn"
			if err := store.SetMailFirm(db, m.Account, m.UID, cold.Firm); err != nil {
				return err
			}
		}
		if err := store.SetApplication(db, cold.ID, "closed", note); err != nil {
			return err
		}
	}
	return nil
}

// notShortlisted marks a mail about one round, not the application.
var notShortlisted = regexp.MustCompile(`(?:not|n't) (?:been )?shortlisted`)

// open is every status of an application still waiting on the firm.
var open = []string{"submitted", "progress", "offer", "needs-you"}

// closeRejected closes the application rejection m is about: the open one
// whose role the mail names, else the firm's only open one. A named role
// already closed, two candidates, or "not shortlisted" close nothing, and
// the mail stays pending.
func (srt *sorter) closeRejected(db string, m store.Message) error {
	text := strings.ToLower(m.Subject + " " + m.Snippet)
	if notShortlisted.MatchString(text) {
		return nil
	}
	apps, err := store.Applications(db)
	if err != nil {
		return err
	}
	apps = slices.DeleteFunc(apps, func(a store.Application) bool { return !strings.EqualFold(a.Firm, m.Firm) })
	named := slices.DeleteFunc(slices.Clone(apps), func(a store.Application) bool {
		return a.Role == "" || !regexp.MustCompile(`(?:^|\W)`+regexp.QuoteMeta(strings.ToLower(a.Role))+`(?:\W|$)`).MatchString(text)
	})
	if len(named) > 0 {
		apps = named
	}
	apps = slices.DeleteFunc(apps, func(a store.Application) bool { return !slices.Contains(open, a.Status) })
	if len(apps) != 1 {
		return nil
	}
	day := srt.now
	if d, err := time.Parse(time.RFC3339, m.Date); err == nil {
		day = d
	}
	if err := store.SetApplication(db, apps[0].ID, "closed", "rejected "+day.In(srt.loc).Format("2 Jan")); err != nil {
		return err
	}
	_, err = store.HandleMail(db, m.Account, m.UID)
	return err
}

// firmNews are the classes about one firm's hiring: one with no firm is
// from a sender nobody logged.
var firmNews = []string{"rejection", "progress", "offer", "human-asks"}

// nextStep is each judgement class's default next step.
var nextStep = map[string]string{
	"human-asks": "draft a reply in its thread",
	"linkedin":   "run the LinkedIn reply flow",
	"placecom":   "run the on-campus sync",
	"bounce":     "retry another published address",
	"rejection":  "no single open application: close it by hand",
	"progress":   "no date found: read it",
}

// mailPending lists the unhandled mail that needs the student, offers
// first: id | class | firm | sender | subject | thread | next step, or 0.
func mailPending(w world) string {
	d, err := details(w.Profile)
	if err != nil {
		return "error: " + err.Error()
	}
	ms, err := store.PendingMail(filepath.Join(w.Profile, "bpe.db"), append([]string{"bounce", "linkedin", "placecom"}, firmNews...))
	if err != nil {
		return "error: " + err.Error()
	}
	var out []string
	for _, m := range ms {
		firm, step := cmp.Or(m.Firm, "-"), nextStep[m.Class]
		if m.Firm == "" && slices.Contains(firmNews, m.Class) {
			firm = "?"
		}
		switch {
		case m.Class == "offer":
			step = "OFFER: tell the student now"
		case slices.Contains(firmNews, m.Class) && m.Firm == "":
			step = "unknown sender: list it, log nothing"
		case m.Start != "":
			step = "slot " + m.Start
		case m.Class == "bounce" && m.Firm != "":
			step = "founders on LinkedIn: /apply-referral"
		}
		out = append(out, strings.Join([]string{mailID(d, m), m.Class, firm, m.Sender, m.Subject, "thread " + m.Thread, step}, " | "))
	}
	if out == nil {
		return "0"
	}
	return strings.Join(out, "\n")
}

// mailID names mail m as <emails field>:<uid>, or <address>:<uid> when
// no field holds its address.
func mailID(d map[string]string, m store.Message) string {
	return cmp.Or(emailField(d, m.Account), m.Account) + ":" + strconv.Itoa(m.UID)
}

// emailField is the first field under [emails] that holds address, or "".
func emailField(d map[string]string, address string) string {
	for _, k := range slices.Sorted(maps.Keys(d)) {
		if f, ok := strings.CutPrefix(k, "emails."); ok && d[k] == address {
			return f
		}
	}
	return ""
}

// mailHandled marks mail handled, by id or --upto <date> for every mail
// dated before that day, and prints how many it marked: handled <n>.
func mailHandled(w world, args []string) string {
	d, err := details(w.Profile)
	if err != nil {
		return "error: " + err.Error()
	}
	db, n := filepath.Join(w.Profile, "bpe.db"), 0
	if args[0] == "--upto" {
		n, err = store.HandleMailBefore(db, args[1])
	}
	for _, id := range args {
		if err != nil || args[0] == "--upto" {
			break
		}
		account, uid := mailAt(d, id)
		var k int
		k, err = store.HandleMail(db, account, uid)
		n += k
	}
	if err != nil {
		return "error: " + err.Error()
	}
	return "handled " + strconv.Itoa(n) + backup(w.Profile, "Handle mail", "bpe.db")
}

// mailShow prints one mail's line, its snippet and a Gmail link to it.
func mailShow(w world, id string) string {
	d, err := details(w.Profile)
	if err != nil {
		return "error: " + err.Error()
	}
	account, uid := mailAt(d, id)
	m, ok, err := store.Mail(filepath.Join(w.Profile, "bpe.db"), account, uid)
	if err != nil {
		return "error: " + err.Error()
	}
	if !ok {
		return "error: no mail " + id
	}
	return strings.Join([]string{id, m.Class, cmp.Or(m.Firm, "-"), m.Sender, m.Subject, m.Date}, " | ") + "\n" + m.Snippet +
		"\nhttps://mail.google.com/mail/u/?authuser=" + m.Account + "#search/" + url.QueryEscape("rfc822msgid:"+m.MessageID)
}

// mailAt is the address and UID a mail id names: the inverse of mailID.
func mailAt(d map[string]string, id string) (string, int) {
	i := strings.LastIndex(id, ":")
	uid, _ := strconv.Atoi(id[i+1:])
	account := id[:max(i, 0)]
	return cmp.Or(d["emails."+account], account), uid
}
