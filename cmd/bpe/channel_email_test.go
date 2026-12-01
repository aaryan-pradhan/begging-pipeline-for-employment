package main

import (
	"os"
	"path/filepath"
	"strings"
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
