package main

import (
	"errors"
	"fmt"
	"net/mail"
	"net/textproto"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	mailer "github.com/aaryan-pradhan/begging-pipeline-for-employment/channel/email"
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
	if refused := emailRefusals(w, db, r.Firm, to.Address); refused != "" {
		return refused
	}
	d, err := details(w.Profile)
	if err != nil {
		return "error: " + err.Error()
	}
	from := mail.Address{Name: d["name"], Address: d["emails.offcampus"]}
	if from.Address == "" {
		return "error: details.toml has no emails.offcampus"
	}
	file := strings.Join(strings.Fields(from.Name), "_") + "_CV.pdf"
	subject, body := strings.TrimSpace(subject), strings.TrimSpace(rest)
	if dry {
		return fmt.Sprintf("would send:\nFrom: %s <%s>\nTo: %s <%s>\nSubject: %s\nAttach: %s (%s)\n\n%s",
			from.Name, from.Address, to.Name, to.Address, subject, file, r.CV, body)
	}
	s, err := secrets(w.Profile)
	if err != nil {
		return "error: " + err.Error()
	}
	pass := s["MAIL_PASSWORD_OFFCAMPUS"]
	if pass == "" {
		return "error: secrets.env has no MAIL_PASSWORD_OFFCAMPUS"
	}
	b, err := os.ReadFile(pdf)
	if err != nil {
		return "error: " + err.Error()
	}
	log := store.Send{ReviewID: r.ID, Channel: "email", Firm: r.Firm, Text: r.Text, At: w.Now().Format(time.DateTime)}
	if failed := deliver(w, db, log, from.Address, pass, to.Address, mailer.Message(from, *to, subject, "", body, mailer.File{Name: file, PDF: b})); failed != "" {
		return failed
	}
	return addApplication(w, []string{r.Firm, "Cold email", "", "mailto:" + to.Address, r.CV, "submitted", "via email; review " + id})
}

// deliver sends msg once, logged in as from, and logs the send as sent or
// failed. It returns "" once sent, or the error line.
func deliver(w world, db string, log store.Send, from, pass, to string, msg []byte) string {
	// No retry: a send that failed may still have gone out.
	if err := mailer.Send(w.SMTP, w.TLS, from, pass, from, to, msg); err != nil {
		reason := err.Error()
		if te := (*textproto.Error)(nil); errors.As(err, &te) {
			reason = fmt.Sprintf("%d %s", te.Code, te.Msg) // the server's reply as it sent it, unquoted
		}
		log.Result = "failed: " + reason
		if err := store.LogSend(db, "failed", log); err != nil {
			return "error: " + err.Error()
		}
		return "error: send failed: " + reason + backup(w.Profile, "Log failed send of review "+strconv.Itoa(log.ReviewID), "bpe.db")
	}
	log.Result = "sent"
	if err := store.LogSend(db, "sent", log); err != nil {
		return "error: sent, but not logged: " + err.Error()
	}
	return ""
}

// sendReply sends approved reply review id in the thread of stored mail
// mailID, from the account it came in on, each CV the review names
// ("A+B") attached. No limit applies: the student asked for it.
func sendReply(w world, id, mailID string, dry bool) string {
	if err := needProfile(w.Profile); err != nil {
		return "error: " + err.Error()
	}
	db := filepath.Join(w.Profile, "bpe.db")
	r, msg := approved(db, id, "reply")
	if msg != "" {
		return msg
	}
	d, err := details(w.Profile)
	if err != nil {
		return "error: " + err.Error()
	}
	account, uid := mailAt(d, mailID)
	m, ok, err := store.Mail(db, account, uid)
	if err != nil {
		return "error: " + err.Error()
	}
	if !ok || m.MessageID == "" {
		return "error: no stored mail " + mailID + " with a Message-ID"
	}
	to, err := mail.ParseAddress(r.Person)
	if err != nil {
		return "error: need an address in who"
	}
	subject := m.Subject
	if !strings.HasPrefix(strings.ToLower(subject), "re:") {
		subject = "Re: " + subject
	}
	from := mail.Address{Name: d["name"], Address: m.Account}
	var files []mailer.File
	var names []string
	for _, cv := range strings.Split(r.CV, "+") {
		if r.CV == "" {
			break
		}
		b, err := os.ReadFile(filepath.Join(w.Profile, "cv", cv+".pdf"))
		if err != nil {
			return "error: no CV file profile/cv/" + cv + ".pdf"
		}
		files = append(files, mailer.File{Name: strings.Join(strings.Fields(from.Name), "_") + "_" + cv + ".pdf", PDF: b})
		names = append(names, files[len(files)-1].Name)
	}
	body := strings.TrimSpace(r.Text)
	if dry {
		attach := ""
		if names != nil {
			attach = "Attach: " + strings.Join(names, ", ") + "\n"
		}
		return fmt.Sprintf("would send:\nFrom: %s <%s>\nTo: %s <%s>\nSubject: %s\nIn-Reply-To: %s\n%s\n%s",
			from.Name, from.Address, to.Name, to.Address, subject, m.MessageID, attach, body)
	}
	s, err := secrets(w.Profile)
	if err != nil {
		return "error: " + err.Error()
	}
	key := "MAIL_PASSWORD_" + strings.ToUpper(emailField(d, m.Account))
	pass := s[key]
	if pass == "" {
		return "error: secrets.env has no " + key
	}
	log := store.Send{ReviewID: r.ID, Channel: "reply", Firm: r.Firm, Text: r.Text, At: w.Now().Format(time.DateTime)}
	if failed := deliver(w, db, log, from.Address, pass, to.Address, mailer.Message(from, *to, subject, m.MessageID, body, files...)); failed != "" {
		return failed
	}
	return "review " + id + " sent in thread " + mailID + backup(w.Profile, "Send review "+id, "bpe.db")
}

// emailRefusals is one error line per reason not to cold-email firm at
// address to today, or "": already cold-emailed (an application to a
// mailto: url, or any email send, failed included, aliases counting),
// past the new-firm cap (unless the firm was reached before), or past
// the email cap, or 3 bounces today. One retry is allowed: when the
// firm's only mailto: application bounced, at most one email went out,
// and to is new.
func emailRefusals(w world, db, firm, to string) string {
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
	d, err := details(w.Profile)
	if err != nil {
		return "error: " + err.Error()
	}
	loc, err := zone(d)
	if err != nil {
		return "error: " + err.Error()
	}
	now := w.Now().In(loc)
	bounces, err := store.Bounces(db, d["emails.offcampus"], time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).UTC().Format(time.RFC3339))
	if err != nil {
		return "error: " + err.Error()
	}
	mailed := slices.DeleteFunc(slices.Clone(apps), func(a store.Application) bool { return !strings.HasPrefix(a.URL, "mailto:") || !fs.same(a.Firm, firm) })
	emailed := slices.DeleteFunc(slices.Clone(sends), func(s store.Send) bool { return s.Channel != "email" || !fs.same(s.Firm, firm) })
	retry := len(mailed) == 1 && len(emailed) <= 1 && mailed[0].Status == "closed" && mailed[0].Note == "email bounced" &&
		!strings.EqualFold(mailed[0].URL, "mailto:"+to)
	var out []string
	if !retry && len(mailed) > 0 {
		out = append(out, "error: already cold-emailed "+firm+": "+mailed[0].URL)
	} else if !retry && len(emailed) > 0 {
		out = append(out, "error: already cold-emailed "+firm+": sent "+emailed[0].At)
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
	if bounces >= 3 { // the address list is bad, or the account is being flagged
		out = append(out, fmt.Sprintf("error: %d bounces today: stop and tell the student", bounces))
	}
	return strings.Join(out, "\n")
}
