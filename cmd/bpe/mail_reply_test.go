package main

import (
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"testing"
	"time"
)

// replyText is a fake reply with no claims to check.
const replyText = "Hi Ann,\n\nThe morning slot works for me.\n\nAsha"

// replyWorld polls Ann's "Interview slots" mail (offcampus:9) and Cy's
// mail to the campus address (campus:4), and gives the profile a second
// CV, CV_Data.
func replyWorld(t *testing.T) (world, *fakeIMAP, *fakeSMTP) {
	t.Helper()
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	smtp := newFakeSMTP(t, &w)
	write(t, w, "cv/CV_Quant.txt", "Asha Rao\nMomentum backtest: 12.4% a year\n")
	write(t, w, "cv/CV_Data.pdf", "%PDF-1.4 fake data")
	write(t, w, "cv/CV_Data.txt", "Asha Rao\nImage classifier: 99.58% accuracy\n")
	s.add(offcampus, 9, "2026-01-10", "Ann Lee <ann@acme.example.com>", "Interview slots", "Which slot suits you?")
	s.add("asha.rao@college.example.org", 4, "2026-01-10", "Cy Dee <cy@initech.example.com>", "RE: Interview slots", "Which slot suits you?")
	bpe(w, "mail", "poll")
	return w, s, smtp
}

// approvedReply queues text as a reply to who with cv ("-" for none),
// approves it, and returns its id.
func approvedReply(t *testing.T, w world, who, cv, text string) string {
	t.Helper()
	out, _ := bpe(w, "review", "add", "reply", "-", who, cv, "asks for a slot", draft(t, text))
	id, ok := strings.CutPrefix(strings.TrimSpace(out), "review ")
	if id, ok = strings.CutSuffix(id, " pending"); !ok {
		t.Fatalf("review add: %q", out)
	}
	want(t, w, "review "+id+" approved", 0, "review", "approve", id)
	return id
}

// sentMail is the message the fake SMTP server got, and the name of each
// of its attachments.
func sentMail(t *testing.T, s *fakeSMTP) (*mail.Message, []string) {
	t.Helper()
	s.mu.Lock()
	data := s.data
	s.mu.Unlock()
	m, err := mail.ReadMessage(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	_, params, _ := mime.ParseMediaType(m.Header.Get("Content-Type"))
	mr := multipart.NewReader(m.Body, params["boundary"])
	var files []string
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if p.FileName() != "" {
			files = append(files, p.FileName())
		}
	}
	return m, files
}

func TestAReplyGoesOutInItsThread(t *testing.T) {
	w, _, s := replyWorld(t)
	id := approvedReply(t, w, "Ann Lee <ann@acme.example.com>", "-", replyText)
	want(t, w, "review "+id+" sent in thread offcampus:9", 0, "send", "email", id, "--reply", "offcampus:9")
	s.mu.Lock()
	login, from, to := s.login, s.from, s.to
	s.mu.Unlock()
	if login != "\x00asha.rao@example.com\x00example-app-password" || from != "FROM:<asha.rao@example.com>" || to != "TO:<ann@acme.example.com>" {
		t.Fatalf("login %q, from %q, to %q", login, from, to)
	}
	m, files := sentMail(t, s)
	h := m.Header
	if got := strings.Join([]string{h.Get("From"), h.Get("To"), h.Get("Subject"), h.Get("In-Reply-To"), h.Get("References")}, " | "); got !=
		`"Asha Rao" <asha.rao@example.com> | "Ann Lee" <ann@acme.example.com> | Re: Interview slots | <9@mail.example.com> | <9@mail.example.com>` {
		t.Fatalf("headers: %s", got)
	}
	wantRows(t, "attachments", files)
	wantRows(t, "reviews", query(t, w, "SELECT status FROM reviews"), "sent")
	wantRows(t, "sends", query(t, w, "SELECT channel, result FROM sends"), "reply | sent")
	wantRows(t, "applications", query(t, w, "SELECT count(*) FROM applications"), "0")
}

func TestAReplyGoesOutFromTheAccountTheMailCameIn(t *testing.T) {
	w, _, s := replyWorld(t)
	write(t, w, "secrets.env", "MAIL_PASSWORD_OFFCAMPUS=example-app-password\nMAIL_PASSWORD_CAMPUS=campus-app-password\n")
	id := approvedReply(t, w, "Cy Dee <cy@initech.example.com>", "-", strings.Replace(replyText, "Ann", "Cy", 1))
	want(t, w, "review "+id+" sent in thread campus:4", 0, "send", "email", id, "--reply", "campus:4")
	s.mu.Lock()
	login := s.login
	s.mu.Unlock()
	m, _ := sentMail(t, s)
	if login != "\x00asha.rao@college.example.org\x00campus-app-password" || m.Header.Get("From") != `"Asha Rao" <asha.rao@college.example.org>` {
		t.Fatalf("login %q, from %q", login, m.Header.Get("From"))
	}
	if got := m.Header.Get("Subject"); got != "RE: Interview slots" { // already a reply's subject
		t.Fatalf("subject %q", got)
	}
}

func TestAReplyAttachesEveryCVItNames(t *testing.T) {
	w, _, s := replyWorld(t)
	id := approvedReply(t, w, "Ann Lee <ann@acme.example.com>", "CV_Quant+CV_Data", replyText)
	want(t, w, "review "+id+" sent in thread offcampus:9", 0, "send", "email", id, "--reply", "offcampus:9")
	_, files := sentMail(t, s)
	wantRows(t, "attachments", files, "Asha_Rao_CV_Quant.pdf", "Asha_Rao_CV_Data.pdf")
}

func TestNoLimitHoldsBackAReply(t *testing.T) {
	w, imap, _ := replyWorld(t)
	for uid := 20; uid < 23; uid++ {
		bounce(imap, uid, "2026-01-15", "nobody@acme.example.com")
	}
	bpe(w, "mail", "poll", "offcampus")
	for _, limit := range []string{"email", "firms"} {
		if out, code := bpe(w, "caps", limit, "0"); code != 0 {
			t.Fatalf("caps %s 0: %q", limit, out)
		}
	}
	id := approvedReply(t, w, "Ann Lee <ann@acme.example.com>", "-", replyText)
	want(t, w, "review "+id+" sent in thread offcampus:9", 0, "send", "email", id, "--reply", "offcampus:9")
}

func TestAReplyDryRunShowsTheMailAndWritesNothing(t *testing.T) {
	w, _, _ := replyWorld(t)
	id := approvedReply(t, w, "Ann Lee <ann@acme.example.com>", "CV_Quant+CV_Data", replyText)
	want(t, w, `would send:
From: Asha Rao <asha.rao@example.com>
To: Ann Lee <ann@acme.example.com>
Subject: Re: Interview slots
In-Reply-To: <9@mail.example.com>
Attach: Asha_Rao_CV_Quant.pdf, Asha_Rao_CV_Data.pdf

`+replyText, 0, "send", "email", id, "--reply", "offcampus:9", "--dry-run")
	wantRows(t, "reviews", query(t, w, "SELECT status FROM reviews"), "approved")
	wantRows(t, "sends", query(t, w, "SELECT count(*) FROM sends"), "0")
}

func TestAReplyNeedsAnApprovedReplyReview(t *testing.T) {
	w, _, _ := replyWorld(t)
	want(t, w, "review 1 pending", 0, "review", "add", "reply", "-", "Ann Lee <ann@acme.example.com>", "-", "x", draft(t, replyText))
	want(t, w, "error: review 1 is pending, not approved", 1, "send", "email", "1", "--reply", "offcampus:9")
	want(t, w, "review 2 pending", 0, "review", "add", "email", "Acme", "Ann Lee <ann@acme.example.com>", "CV_Quant", "x", draft(t, "Subject: Hello\n\n"+replyText))
	want(t, w, "review 2 approved", 0, "review", "approve", "2")
	want(t, w, "error: review 2 is email, not reply", 1, "send", "email", "2", "--reply", "offcampus:9")
}

func TestAReplyNeedsAStoredMailWithAMessageID(t *testing.T) {
	w, s, _ := replyWorld(t)
	s.addRaw(offcampus, 10, time.Date(2026, 1, 11, 0, 0, 0, 0, time.UTC), "From: Ann Lee <ann@acme.example.com>\r\nSubject: Slots\r\n\r\nWhich slot?\r\n")
	bpe(w, "mail", "poll", "offcampus")
	id := approvedReply(t, w, "Ann Lee <ann@acme.example.com>", "-", replyText)
	for _, mailID := range []string{"offcampus:99", "offcampus:10"} {
		want(t, w, "error: no stored mail "+mailID+" with a Message-ID", 1, "send", "email", id, "--reply", mailID)
	}
}

func TestAReplyChecksClaimsAgainstEveryCVItNames(t *testing.T) {
	w, _, _ := replyWorld(t)
	text := "Hi Ann,\n\nMy backtest returned 12.4% a year; my classifier reached 99.58% accuracy.\n\nAsha"
	want(t, w, "review 1 pending", 0, "review", "add", "reply", "-", "Ann Lee <ann@acme.example.com>", "CV_Quant+CV_Data", "x", draft(t, text))
	want(t, w, "error: no CV file profile/cv/CV_Nope.pdf", 1, "review", "add", "reply", "-", "Ann Lee <ann@acme.example.com>", "CV_Quant+CV_Nope", "x", draft(t, replyText))
}
