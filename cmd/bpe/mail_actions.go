package main

import (
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/aaryan-pradhan/begging-pipeline-for-employment/store"
)

// act updates the tracker after a poll stores new mail m: a rejection
// closes the application it is about.
func (srt *sorter) act(db string, m store.Message) error {
	if m.Class == "rejection" && m.Firm != "" {
		return srt.closeRejected(db, m)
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
