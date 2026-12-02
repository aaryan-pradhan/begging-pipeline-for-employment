package main

import (
	"regexp"
	"slices"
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
