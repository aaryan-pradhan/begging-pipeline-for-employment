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
