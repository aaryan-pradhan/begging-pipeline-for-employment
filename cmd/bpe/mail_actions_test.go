package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// apply logs one off-campus application to firm for role at url, with status.
func apply(t *testing.T, w world, firm, role, url, status string) {
	t.Helper()
	if out, _ := bpe(w, "add", "applications", firm, role, "Pune", url, "CV_Software", status); !strings.HasPrefix(out, "added: ") {
		t.Fatal(out)
	}
}

// statuses is every application's "firm · role · status[:note]", oldest first.
func statuses(t *testing.T, w world) []string {
	t.Helper()
	return query(t, w, "SELECT firm || ' · ' || role || ' · ' || status || coalesce(':' || note, '') FROM applications ORDER BY id")
}

func wantRows(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("%s:\n got %q\nwant %q", what, got, want)
	}
}

const rejectionText = "Thank you for your time. Unfortunately, we will not be moving forward with your application."

func TestARejectionEmailClosesTheRightApplication(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	apply(t, w, "Acme", "SDE", "https://jobs.example.com/1", "submitted")
	s.add(offcampus, 5, "2026-01-10", "Acme Careers <careers@acme.example.com>", "Your application", rejectionText)
	bpe(w, "mail", "poll", "offcampus")
	wantRows(t, "applications", statuses(t, w), "Acme · SDE · closed:rejected 10 Jan")
	wantRows(t, "messages", query(t, w, "SELECT class, handled FROM messages"), "rejection | 1")
}

// rejectedBy polls one mail from Acme, sent at 10:00 IST on 10 Jan, into a
// tracker holding apps, each "role: status", and returns the applications
// and the mail's class and handled flag.
func rejectedBy(t *testing.T, subject, body string, apps ...string) ([]string, []string) {
	t.Helper()
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	for i, a := range apps {
		role, status, _ := strings.Cut(a, ": ")
		apply(t, w, "Acme", role, fmt.Sprintf("https://jobs.example.com/%d", i), status)
	}
	s.add(offcampus, 5, "2026-01-10", "Acme Careers <careers@acme.example.com>", subject, body)
	bpe(w, "mail", "poll", "offcampus")
	return statuses(t, w), query(t, w, "SELECT class, handled FROM messages")
}

func TestARejectionNamingARoleClosesThatRole(t *testing.T) {
	apps, mail := rejectedBy(t, "Your Data Analyst application", rejectionText, "SDE: submitted", "Data Analyst: submitted")
	wantRows(t, "applications", apps, "Acme · SDE · submitted", "Acme · Data Analyst · closed:rejected 10 Jan")
	wantRows(t, "messages", mail, "rejection | 1")
}

func TestARejectionNamingAClosedRoleChangesNothing(t *testing.T) {
	apps, mail := rejectedBy(t, "Your SDE application", rejectionText, "SDE: closed:rejected 2 Jan", "Analyst: submitted")
	wantRows(t, "applications", apps, "Acme · SDE · closed:rejected 2 Jan", "Acme · Analyst · submitted")
	wantRows(t, "messages", mail, "rejection | 0")
}

func TestARejectionWithTwoCandidatesChangesNothing(t *testing.T) {
	apps, mail := rejectedBy(t, "Your application", rejectionText, "SDE: submitted", "Analyst: progress:called")
	wantRows(t, "applications", apps, "Acme · SDE · submitted", "Acme · Analyst · progress:called")
	wantRows(t, "messages", mail, "rejection | 0")
}

func TestARoleIsNamedOnlyAsAWholeWordInAnyCase(t *testing.T) {
	apps, _ := rejectedBy(t, "Your sde application", rejectionText, "SDET: submitted", "SDE: progress:called")
	wantRows(t, "applications", apps, "Acme · SDET · submitted", "Acme · SDE · closed:rejected 10 Jan")
}

func TestOnlyAnOpenApplicationCloses(t *testing.T) {
	apps, mail := rejectedBy(t, "Your application", rejectionText, "SDE: closed:withdrew", "Analyst: skipped")
	wantRows(t, "applications", apps, "Acme · SDE · closed:withdrew", "Acme · Analyst · skipped")
	wantRows(t, "messages", mail, "rejection | 0")
	for _, status := range []string{"progress:called", "offer", "needs-you"} {
		apps, _ := rejectedBy(t, "Your application", rejectionText, "SDE: "+status)
		wantRows(t, "applications", apps, "Acme · SDE · closed:rejected 10 Jan")
	}
}

func TestNotShortlistedNeverClosesAnApplication(t *testing.T) {
	for _, body := range []string{"You have not been shortlisted for the SDE role.", "Unfortunately you have not been shortlisted for SDE."} {
		apps, mail := rejectedBy(t, "SDE update", body, "SDE: submitted")
		wantRows(t, "applications", apps, "Acme · SDE · submitted")
		if mail[0] != "progress | 0" && mail[0] != "rejection | 0" {
			t.Fatalf("%q: mail %q, want it unhandled", body, mail)
		}
	}
}

// rejectedAt polls one Acme rejection whose raw Date header is date ("" for none).
func rejectedAt(t *testing.T, date string) []string {
	t.Helper()
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	apply(t, w, "Acme", "SDE", "https://jobs.example.com/1", "submitted")
	if date != "" {
		date = "Date: " + date + "\r\n"
	}
	s.addRaw(offcampus, 5, time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC), "From: Acme Careers <careers@acme.example.com>\r\nSubject: Your application\r\n"+
		date+"Message-ID: <5@mail.example.com>\r\n\r\n"+rejectionText+"\r\n")
	bpe(w, "mail", "poll", "offcampus")
	return statuses(t, w)
}

func TestARejectionIsDatedInTheProfilesZone(t *testing.T) {
	wantRows(t, "applications", rejectedAt(t, "Sat, 10 Jan 2026 02:00:00 +0530"), "Acme · SDE · closed:rejected 10 Jan")
}

func TestARejectionWithNoDateIsDatedToday(t *testing.T) {
	wantRows(t, "applications", rejectedAt(t, ""), "Acme · SDE · closed:rejected 15 Jan")
}

// bounce puts a delivery failure for address into the offcampus box as uid.
func bounce(s *fakeIMAP, uid int, day, address string) {
	s.add(offcampus, uid, day, "Mail Delivery Subsystem <mailer-daemon@mail.example.net>", "Delivery Status Notification (Failure)",
		"Address not found. Your message wasn't delivered to "+address+" because the address couldn't be found.")
}

func TestTheFirstBounceClosesTheColdEmail(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	apply(t, w, "Acme", "Cold email", "mailto:ann@acme.example.com", "submitted")
	bounce(s, 5, "2026-01-10", "ANN@acme.example.com")
	bpe(w, "mail", "poll", "offcampus")
	wantRows(t, "applications", statuses(t, w), "Acme · Cold email · closed:email bounced")
	wantRows(t, "messages", query(t, w, "SELECT class, coalesce(firm, '-'), handled FROM messages"), "bounce | - | 0")
}

func TestTheFirmsSecondBounceSendsItToLinkedIn(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	apply(t, w, "Example Capital", "Cold email", "mailto:ann@ecap.example.com", "submitted")
	bounce(s, 5, "2026-01-10", "ann@ecap.example.com")
	bpe(w, "mail", "poll", "offcampus")
	apply(t, w, "ECap", "Cold email", "mailto:bo@ecap.example.com", "submitted") // firms.md: ECap is Example Capital
	bounce(s, 6, "2026-01-11", "bo@ecap.example.com")
	bpe(w, "mail", "poll", "offcampus")
	wantRows(t, "applications", statuses(t, w), "Example Capital · Cold email · closed:email bounced", "ECap · Cold email · closed:founders on LinkedIn")
	wantRows(t, "messages", query(t, w, "SELECT uid, coalesce(firm, '-') FROM messages ORDER BY uid"), "5 | -", "6 | ECap")
}

func TestABounceForNoOpenColdEmailChangesNothing(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	apply(t, w, "Acme", "Cold email", "mailto:ann@acme.example.com", "closed:email bounced")
	apply(t, w, "Acme", "SDE", "https://jobs.example.com/1", "submitted")
	bounce(s, 5, "2026-01-10", "ann@acme.example.com")
	bounce(s, 6, "2026-01-10", "nobody@acme.example.com")
	bpe(w, "mail", "poll", "offcampus")
	wantRows(t, "applications", statuses(t, w), "Acme · Cold email · closed:email bounced", "Acme · SDE · submitted")
}

// events polls progress mail into a tracker that knows Acme and returns
// every event as "kind | company | start | what", oldest first.
func events(t *testing.T, mails ...[3]string) []string {
	t.Helper()
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	apply(t, w, "Acme", "SDE", "https://jobs.example.com/1", "submitted")
	for i, m := range mails { // from, subject, body
		s.add(offcampus, i+1, "2026-01-10", m[0], m[1], m[2])
	}
	bpe(w, "mail", "poll", "offcampus")
	return query(t, w, "SELECT kind, company, start, what FROM events ORDER BY id")
}

const acmeTalent = "Acme Talent <talent@acme.example.com>"

func TestADatedInterviewMailAddsAnInterview(t *testing.T) {
	wantRows(t, "events", events(t, [3]string{acmeTalent, "Acme interview", "Your interview is on 15 Jan 2026 at 10:00 AM IST."}),
		"INTERVIEW | Acme | 2026-01-15T10:00 | Acme interview")
}

func TestADatedTestMailAddsATest(t *testing.T) {
	wantRows(t, "events", events(t, [3]string{acmeTalent, "Acme online assessment", "Test start: 16 Jan 2026, 05:00 PM IST"}),
		"TEST | Acme | 2026-01-16T17:00 | Acme online assessment")
}

func TestAReminderAddsNoSecondEvent(t *testing.T) {
	wantRows(t, "events", events(t,
		[3]string{acmeTalent, "Acme online assessment", "Test start: 16 Jan 2026, 05:00 PM IST"},
		[3]string{acmeTalent, "Reminder: Acme online assessment", "Test start: 16 Jan 2026, 05:00 PM IST"},
		[3]string{acmeTalent, "Acme online assessment rescheduled", "Test start: 17 Jan 2026, 05:00 PM IST"}),
		"TEST | Acme | 2026-01-16T17:00 | Acme online assessment", "TEST | Acme | 2026-01-17T17:00 | Acme online assessment rescheduled")
}

func TestNoEventWithoutADateOrAFirm(t *testing.T) {
	wantRows(t, "events", events(t,
		[3]string{acmeTalent, "Acme online assessment", "Please take it this week."},
		[3]string{"Talent <talent@unknown.example.com>", "Online assessment", "Test start: 16 Jan 2026, 05:00 PM IST"}))
}
