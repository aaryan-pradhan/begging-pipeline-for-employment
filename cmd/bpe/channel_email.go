package main

import (
	"fmt"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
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
