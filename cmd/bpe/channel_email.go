package main

import (
	"fmt"
	"net/mail"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/aaryan-pradhan/begging-pipeline-for-employment/store"
)

// sendEmail sends approved review id as a cold email from the off-campus
// address, the CV attached.
func sendEmail(w world, id string, dry bool) string {
	if err := needProfile(w.Profile); err != nil {
		return "error: " + err.Error()
	}
	db := filepath.Join(w.Profile, "bpe.db")
	r, msg := approved(db, id, "email")
	if msg != "" {
		return msg
	}
	first, rest, _ := strings.Cut(r.Text, "\n")
	subject, hasSubject := strings.CutPrefix(first, "Subject:")
	to, err := mail.ParseAddress(r.Person)
	if !hasSubject || err != nil {
		return `error: need a "Subject:" first line and an address in who`
	}
	pdf := filepath.Join(w.Profile, "cv", r.CV+".pdf")
	if _, err := os.Stat(pdf); err != nil {
		return "error: no CV file profile/cv/" + r.CV + ".pdf"
	}
	if refused := emailRefusals(w, db, r.Firm); refused != "" {
		return refused
	}
	d, err := details(w.Profile)
	if err != nil {
		return "error: " + err.Error()
	}
	from := d["name"] + " <" + d["emails.offcampus"] + ">"
	file := strings.Join(strings.Fields(d["name"]), "_") + "_CV.pdf"
	subject, body := strings.TrimSpace(subject), strings.TrimSpace(rest)
	if dry {
		return fmt.Sprintf("would send:\nFrom: %s\nTo: %s <%s>\nSubject: %s\nAttach: %s (%s)\n\n%s", from, to.Name, to.Address, subject, file, r.CV, body)
	}
	return "error: not yet"
}

// emailRefusals is one error line per reason not to cold-email firm today,
// or "": already cold-emailed (an application to a mailto: url, or any
// email send, failed included, aliases counting), past the new-firm cap
// (unless the firm was reached before), or past the email cap.
func emailRefusals(w world, db, firm string) string {
	fs, err := loadFirmSets(w)
	if err != nil {
		return "error: " + err.Error()
	}
	apps, err := store.Applications(db)
	if err != nil {
		return "error: " + err.Error()
	}
	sends, err := store.Sends(db)
	if err != nil {
		return "error: " + err.Error()
	}
	used, limit, err := limitsUsed(w, db)
	if err != nil {
		return "error: " + err.Error()
	}
	var out []string
	if i := slices.IndexFunc(apps, func(a store.Application) bool { return strings.HasPrefix(a.URL, "mailto:") && fs.same(a.Firm, firm) }); i >= 0 {
		out = append(out, "error: already cold-emailed "+firm+": "+apps[i].URL)
	} else if i := slices.IndexFunc(sends, func(s store.Send) bool { return s.Channel == "email" && fs.same(s.Firm, firm) }); i >= 0 {
		out = append(out, "error: already cold-emailed "+firm+": sent "+sends[i].At)
	}
	reached := slices.ContainsFunc(sends, func(s store.Send) bool {
		return slices.Contains([]string{"invite", "dm", "inmail", "email"}, s.Channel) && fs.same(s.Firm, firm)
	})
	if !reached && used["firms"] >= limit["firms"] {
		out = append(out, fmt.Sprintf("error: new-firm cap reached: %d/%d", used["firms"], limit["firms"]))
	}
	if used["email"] >= limit["email"] {
		out = append(out, fmt.Sprintf("error: email cap reached: %d/%d", used["email"], limit["email"]))
	}
	return strings.Join(out, "\n")
}
