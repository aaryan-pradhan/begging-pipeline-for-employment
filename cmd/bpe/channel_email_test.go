package main

import (
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/mail"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// emailWorld is cvWorld with the student's name, sending address and its
// password, review 1 (the email to Ann) approved and review 2 (a dm)
// pending.
func emailWorld(t *testing.T, name string) world {
	t.Helper()
	w := cvWorld(t)
	write(t, w, "details.toml", `name = "`+name+`"
timezone = "Asia/Kolkata"
placement_day = "2026-12-01"

[emails]
offcampus = "asha.rao@example.com"
`)
	write(t, w, "secrets.env", "MAIL_PASSWORD_OFFCAMPUS=example-app-password\n")
	queue(t, w)
	want(t, w, "review 1 approved", 0, "review", "approve", "1")
	return w
}

// body is goodEmail without its Subject line.
var body = strings.TrimSpace(strings.SplitN(goodEmail, "\n", 2)[1])

func TestSendEmailDryRunShowsTheMailAndWritesNothing(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	want(t, w, `would send:
From: Asha Rao <asha.rao@example.com>
To: Ann Lee <ann@zeta.example.com>
Subject: Full-time quant role - Asha Rao (can start now)
Attach: Asha_Rao_CV.pdf (CV_Quant)

`+body, 0, "send", "email", "1", "--dry-run")
	if got := rows(t, w); got != "1 approved, 2 pending" {
		t.Fatalf("reviews: %s", got)
	}
	if got := sends(t, w); len(got) != 0 {
		t.Fatalf("sends: %q", got)
	}
}

func TestSendEmailNeedsAnApprovedReview(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	want(t, w, "error: review 2 is pending, not approved", 1, "send", "email", "2")
}

func TestSendEmailRefusesAnotherChannel(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	want(t, w, "review 2 approved", 0, "review", "approve", "2")
	want(t, w, "error: review 2 is dm, not email", 1, "send", "email", "2")
}

func TestSendEmailOfAnUnknownReview(t *testing.T) {
	want(t, emailWorld(t, "Asha Rao"), "error: no review 9", 1, "send", "email", "9")
}

func TestSendEmailNeedsASubjectAndAnAddress(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	noSubject := draft(t, body)
	want(t, w, "review 3 pending", 0, "review", "add", "email", "Zeta Capital", ann, "CV_Quant", "x", noSubject)
	want(t, w, "review 4 pending", 0, "review", "add", "email", "Zeta Capital", "Ann Lee", "CV_Quant", "x", draft(t, goodEmail))
	want(t, w, "review 3 approved\nreview 4 approved", 0, "review", "approve", "3", "4")
	for _, id := range []string{"3", "4"} {
		want(t, w, `error: need a "Subject:" first line and an address in who`, 1, "send", "email", id, "--dry-run")
	}
}

func TestSendEmailNeedsTheCVFile(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	if err := os.Remove(filepath.Join(w.Profile, "cv", "CV_Quant.pdf")); err != nil {
		t.Fatal(err)
	}
	want(t, w, "error: no CV file profile/cv/CV_Quant.pdf", 1, "send", "email", "1", "--dry-run")
}

func TestSendOnAChannelWithNoPlugIn(t *testing.T) {
	want(t, emailWorld(t, "Asha Rao"), "error: no send for channel dm; want email", 1, "send", "dm", "2")
}

func TestSendEmailRefusesAFirmAlreadyColdEmailedInApplications(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	if out, code := bpe(w, "add", "applications", "Zeta Capital Partners", "Cold email", "", "mailto:bo@zeta.example.com", "CV_Quant", "submitted"); code != 0 {
		t.Fatalf("add: %q", out)
	}
	want(t, w, "error: already cold-emailed Zeta Capital: mailto:bo@zeta.example.com", 1, "send", "email", "1", "--dry-run")
}

func TestSendEmailRefusesAFirmWithAnEarlierEmailSendEvenAFailedOne(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	logSends(t, w, [4]string{"email", "zeta capital", "2026-01-14 09:00:00", "failed: 550 no such user"})
	want(t, w, "error: already cold-emailed Zeta Capital: sent 2026-01-14 09:00:00", 1, "send", "email", "1", "--dry-run")
}

func TestSendEmailRefusesPastTheEmailCap(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	logSends(t, w, [4]string{"email", "Acme", today, "sent"})
	bpe(w, "caps", "email", "1")
	want(t, w, "error: email cap reached: 1/1", 1, "send", "email", "1", "--dry-run")
}

func TestSendEmailRefusesPastTheNewFirmCap(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	logSends(t, w, [4]string{"dm", "Beta", today, "sent"})
	bpe(w, "caps", "firms", "1")
	want(t, w, "error: new-firm cap reached: 1/1", 1, "send", "email", "1", "--dry-run")
}

func TestSendEmailToAFirmAlreadyReachedSkipsTheNewFirmCap(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	logSends(t, w, [4]string{"dm", "Zeta Capital", "2026-01-10 09:00:00", "sent"})
	bpe(w, "caps", "firms", "0")
	if out, code := bpe(w, "send", "email", "1", "--dry-run"); code != 0 || !strings.HasPrefix(out, "would send:") {
		t.Fatalf("got %q (exit %d)", out, code)
	}
}

func TestSendEmailGivesEveryRefusal(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	bpe(w, "add", "applications", "Zeta Capital", "Cold email", "", "mailto:ann@zeta.example.com", "CV_Quant", "submitted")
	bpe(w, "caps", "firms", "0")
	bpe(w, "caps", "email", "0")
	want(t, w, `error: already cold-emailed Zeta Capital: mailto:ann@zeta.example.com
error: new-firm cap reached: 0/0
error: email cap reached: 0/0`, 1, "send", "email", "1", "--dry-run")
}

// fakeSMTP is a mail server over TLS that keeps what it was sent: the
// AUTH PLAIN login, the envelope and the message.
type fakeSMTP struct {
	mu                    sync.Mutex
	conns                 int
	login, from, to, data string
	refuse                string // the reply to RCPT, like "550 5.1.1 no such user"; "" accepts
	refuseLogin           bool
}

func newFakeSMTP(t *testing.T, w *world) *fakeSMTP {
	ln := fakeTLS(t, w)
	s := &fakeSMTP{}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(c)
		}
	}()
	w.SMTP = ln.Addr().String()
	return s
}

func (s *fakeSMTP) serve(c net.Conn) {
	defer c.Close()
	tp := textproto.NewConn(c)
	s.mu.Lock()
	s.conns++
	s.mu.Unlock()
	tp.PrintfLine("220 fake ESMTP")
	for {
		line, err := tp.ReadLine()
		if err != nil {
			return
		}
		verb, arg, _ := strings.Cut(line, " ")
		s.mu.Lock()
		switch strings.ToUpper(verb) {
		case "EHLO":
			tp.PrintfLine("250-fake\r\n250 AUTH PLAIN")
		case "AUTH":
			b, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(arg, "PLAIN "))
			s.login = string(b)
			if s.refuseLogin {
				tp.PrintfLine("535 5.7.8 bad login")
			} else {
				tp.PrintfLine("235 ok")
			}
		case "MAIL":
			s.from = arg
			tp.PrintfLine("250 ok")
		case "RCPT":
			if s.refuse != "" {
				tp.PrintfLine("%s", s.refuse)
			} else {
				s.to = arg
				tp.PrintfLine("250 ok")
			}
		case "DATA":
			tp.PrintfLine("354 go on")
			b, _ := tp.ReadDotBytes()
			s.data = string(b)
			tp.PrintfLine("250 ok")
		case "QUIT":
			tp.PrintfLine("221 bye")
			s.mu.Unlock()
			return
		default:
			tp.PrintfLine("500 what")
		}
		s.mu.Unlock()
	}
}

func TestSendEmailSendsLogsAndRecordsTheApplication(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	s := newFakeSMTP(t, &w)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	git := func(args ...string) string { return gitIn(t, w.Profile, args...) }
	git("init", "-q")
	git("config", "user.name", "Asha Rao")
	git("config", "user.email", "asha@example.com")
	git("add", ".")
	git("commit", "-q", "-m", "Start profile")
	want(t, w, "added: 2026-01-15 | Zeta Capital | Cold email |  | mailto:ann@zeta.example.com | CV_Quant | submitted | via email; review 1", 0, "send", "email", "1")
	if dirty := git("status", "--porcelain"); dirty != "" {
		t.Fatalf("status = %q, want bpe.db backed up", dirty)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.login != "\x00asha.rao@example.com\x00example-app-password" || s.from != "FROM:<asha.rao@example.com>" || s.to != "TO:<ann@zeta.example.com>" {
		t.Fatalf("login %q, from %q, to %q", s.login, s.from, s.to)
	}
	m, err := mail.ReadMessage(strings.NewReader(s.data))
	if err != nil {
		t.Fatal(err)
	}
	if got := m.Header.Get("Subject") + " | " + m.Header.Get("From") + " | " + m.Header.Get("To"); got != `Full-time quant role - Asha Rao (can start now) | "Asha Rao" <asha.rao@example.com> | "Ann Lee" <ann@zeta.example.com>` {
		t.Fatalf("headers: %s", got)
	}
	_, params, _ := mime.ParseMediaType(m.Header.Get("Content-Type"))
	mr := multipart.NewReader(m.Body, params["boundary"])
	text, _ := mr.NextPart()
	if b, _ := io.ReadAll(text); strings.TrimSpace(strings.ReplaceAll(string(b), "\r\n", "\n")) != body {
		t.Fatalf("body: %q", b)
	}
	pdf, _ := mr.NextPart()
	b, _ := io.ReadAll(pdf)
	got, _ := base64.StdEncoding.DecodeString(string(b))
	if pdf.FileName() != "Asha_Rao_CV.pdf" || string(got) != "%PDF-1.4 fake" {
		t.Fatalf("attachment %q: %q", pdf.FileName(), got)
	}
	if got := rows(t, w); got != "1 sent, 2 pending" {
		t.Fatalf("reviews: %s", got)
	}
	if got := sends(t, w); len(got) != 1 || got[0] != "email | Zeta Capital | 1 | sent" {
		t.Fatalf("sends: %q", got)
	}
}

func TestSendEmailFailureIsLoggedOnceAndNotRetried(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	s := newFakeSMTP(t, &w)
	s.mu.Lock()
	s.refuse = "550 5.1.1 no such user"
	s.mu.Unlock()
	want(t, w, "error: send failed: 550 5.1.1 no such user", 1, "send", "email", "1")
	if got := rows(t, w); got != "1 failed, 2 pending" {
		t.Fatalf("reviews: %s", got)
	}
	if got := sends(t, w); len(got) != 1 || got[0] != "email | Zeta Capital | 1 | failed: 550 5.1.1 no such user" {
		t.Fatalf("sends: %q", got)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if got := query(t, w, "SELECT count(*) FROM applications"); got[0] != "0" || s.conns != 1 {
		t.Fatalf("applications %s, connections %d", got[0], s.conns)
	}
}

func TestSendEmailToAnUnreachableServerFails(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	ln := fakeTLS(t, &w)
	w.SMTP = ln.Addr().String()
	ln.Close()
	out, code := bpe(w, "send", "email", "1")
	if !strings.HasPrefix(out, "error: send failed: ") || code != 1 {
		t.Fatalf("got %q (exit %d)", out, code)
	}
	if got := sends(t, w); len(got) != 1 || !strings.HasPrefix(got[0], "email | Zeta Capital | 1 | failed: ") {
		t.Fatalf("sends: %q", got)
	}
	if got := rows(t, w); got != "1 failed, 2 pending" {
		t.Fatalf("reviews: %s", got)
	}
	if got := query(t, w, "SELECT count(*) FROM applications"); got[0] != "0" {
		t.Fatalf("applications: %s", got[0])
	}
}

func TestSendEmailRefusedLoginFails(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	s := newFakeSMTP(t, &w)
	s.mu.Lock()
	s.refuseLogin = true
	s.mu.Unlock()
	want(t, w, "error: send failed: 535 5.7.8 bad login", 1, "send", "email", "1")
	if got := sends(t, w); len(got) != 1 || got[0] != "email | Zeta Capital | 1 | failed: 535 5.7.8 bad login" {
		t.Fatalf("sends: %q", got)
	}
}

func TestSendEmailStopsAtTheDefaultCaps(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	for i := range 15 {
		logSends(t, w, [4]string{"email", fmt.Sprintf("Firm %c", 'A'+i), today, "sent"})
	}
	want(t, w, "error: email cap reached: 15/15", 1, "send", "email", "1", "--dry-run")
	for i := range 5 {
		logSends(t, w, [4]string{"dm", fmt.Sprintf("Firm %c", 'P'+i), today, "sent"})
	}
	want(t, w, "error: new-firm cap reached: 20/20\nerror: email cap reached: 15/15", 1, "send", "email", "1", "--dry-run")
}

func TestSendEmailWithoutAPasswordSendsNothing(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	newFakeSMTP(t, &w)
	write(t, w, "secrets.env", "MAIL_PASSWORD_CAMPUS=example-app-password\n")
	want(t, w, "error: secrets.env has no MAIL_PASSWORD_OFFCAMPUS", 1, "send", "email", "1")
	if got := rows(t, w); got != "1 approved, 2 pending" {
		t.Fatalf("reviews: %s", got)
	}
	if got := sends(t, w); len(got) != 0 {
		t.Fatalf("sends: %q", got)
	}
}

func TestSendEmailNamesTheCVAfterEveryPartOfTheName(t *testing.T) {
	out, _ := bpe(emailWorld(t, "Asha K Rao"), "send", "email", "1", "--dry-run")
	if !strings.Contains(out, "\nAttach: Asha_K_Rao_CV.pdf (CV_Quant)\n") {
		t.Fatalf("got %q", out)
	}
}

// plugInTree is a git tree with a channels.go registering email and fax,
// and the given test files.
func plugInTree(t *testing.T, tests ...string) world {
	files := map[string]string{"cmd/bpe/channels.go": "var plugins = map[string]func(w world, id string, dry bool) string{\n\t\"email\": sendEmail,\n\t\"fax\":   sendFax,\n}\n"}
	for _, f := range tests {
		files[f] = "package main\n"
	}
	return gitTree(t, files)
}

func TestCheckFailsOnAPlugInWithoutATest(t *testing.T) {
	out, code := bpe(plugInTree(t, "cmd/bpe/channel_email_test.go"), "check")
	if !strings.Contains(out, "error: channel plug-in fax has no test: add cmd/bpe/channel_fax_test.go\n") || code != 1 {
		t.Fatalf("got %q (exit %d)", out, code)
	}
	if strings.Contains(out, "plug-in email") {
		t.Fatalf("flagged email, which has its test: %q", out)
	}
}

func TestCheckPassesPlugInsThatEachHaveATest(t *testing.T) {
	if out, _ := bpe(plugInTree(t, "cmd/bpe/channel_email_test.go", "cmd/bpe/channel_fax_test.go"), "check"); strings.Contains(out, "plug-in") {
		t.Fatalf("got %q", out)
	}
}

// bounced gives Zeta Capital a cold email to each of urls, closed as
// bounced, and logs one email send per extra entry in sends.
func bounced(t *testing.T, w world, urls []string, sends ...string) {
	t.Helper()
	for _, url := range urls {
		if out, _ := bpe(w, "add", "applications", "Zeta Capital", "Cold email", "", url, "CV_Quant", "closed:email bounced"); !strings.HasPrefix(out, "added: ") {
			t.Fatal(out)
		}
	}
	for _, result := range sends {
		logSends(t, w, [4]string{"email", "Zeta Capital", "2026-01-14 09:00:00", result})
	}
}

func TestSendEmailRetriesOnceAfterABounceToANewAddress(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	newFakeSMTP(t, &w)
	bounced(t, w, []string{"mailto:bo@zeta.example.com"}, "sent")
	want(t, w, "added: 2026-01-15 | Zeta Capital | Cold email |  | mailto:ann@zeta.example.com | CV_Quant | submitted | via email; review 1", 0, "send", "email", "1")
}

func TestSendEmailRefusesARetryToTheBouncedAddress(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	bounced(t, w, []string{"mailto:ann@zeta.example.com"}, "sent")
	want(t, w, "error: already cold-emailed Zeta Capital: mailto:ann@zeta.example.com", 1, "send", "email", "1", "--dry-run")
}

func TestSendEmailRefusesASecondRetry(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	bounced(t, w, []string{"mailto:bo@zeta.example.com", "mailto:cy@zeta.example.com"}, "sent")
	want(t, w, "error: already cold-emailed Zeta Capital: mailto:bo@zeta.example.com", 1, "send", "email", "1", "--dry-run")
}

func TestSendEmailRefusesARetryAfterTwoSendsEvenAFailedOne(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	bounced(t, w, []string{"mailto:bo@zeta.example.com"}, "sent", "failed: 421 try later")
	want(t, w, "error: already cold-emailed Zeta Capital: mailto:bo@zeta.example.com", 1, "send", "email", "1", "--dry-run")
}

// bouncesOn gives emailWorld's inbox one bounce on each of days.
func bouncesOn(t *testing.T, w *world, days ...string) {
	t.Helper()
	d, _ := os.ReadFile(filepath.Join(w.Profile, "details.toml"))
	write(t, *w, "details.toml", strings.Replace(string(d), "[emails]", "mail_since = \"2026-01-01\"\n\n[emails]", 1))
	rules, _ := os.ReadFile(filepath.Join("..", "..", "example-profile", "mail-rules.md"))
	write(t, *w, "mail-rules.md", string(rules))
	s := newFakeIMAP(t, w)
	for i, day := range days {
		bounce(s, 20+i, day, "nobody@acme.example.com")
	}
	if out, code := bpe(*w, "mail", "poll", "offcampus"); code != 0 {
		t.Fatalf("poll: %q", out)
	}
}

func TestSendEmailStopsAfterThreeBouncesToday(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	bouncesOn(t, &w, "2026-01-15", "2026-01-15", "2026-01-15")
	bpe(w, "caps", "email", "0")
	want(t, w, `error: email cap reached: 0/0
error: 3 bounces today: stop and tell the student`, 1, "send", "email", "1", "--dry-run")
}

func TestSendEmailCountsOnlyTodaysBounces(t *testing.T) {
	w := emailWorld(t, "Asha Rao")
	bouncesOn(t, &w, "2026-01-14", "2026-01-15", "2026-01-15")
	if out, code := bpe(w, "send", "email", "1", "--dry-run"); code != 0 || !strings.HasPrefix(out, "would send:") {
		t.Fatalf("got %q (exit %d)", out, code)
	}
}
