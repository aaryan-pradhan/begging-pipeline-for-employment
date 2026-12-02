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

// wantRows fails unless got is want, row for row; what names the rows.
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
	if out, _ := bpe(w, "mail", "pending"); out != "0\n" {
		t.Fatalf("pending: %q, want 0", out)
	}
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
	out, _ := bpe(w, "mail", "pending")
	if steps := strings.Split(strings.TrimSpace(out), "\n"); len(steps) != 2 ||
		!strings.HasSuffix(steps[0], "| retry another published address") || !strings.HasSuffix(steps[1], " | ECap | Mail Delivery Subsystem <mailer-daemon@mail.example.net> | Delivery Status Notification (Failure) | thread 1800006 | founders on LinkedIn: /apply-referral") {
		t.Fatalf("pending:\n%s", out)
	}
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

func TestPendingListsMailThatNeedsTheStudentOffersFirst(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	apply(t, w, "Acme", "SDE", "https://jobs.example.com/1", "submitted")
	apply(t, w, "Acme", "Analyst", "https://jobs.example.com/2", "submitted")
	apply(t, w, "Kayak", "SDE", "https://jobs.example.com/3", "submitted")
	for _, m := range []struct {
		uid                      int
		day, from, subject, body string
	}{
		{1, "2026-01-08", "Acme Careers <careers@acme.example.com>", "Your application", rejectionText}, // two open Acme roles
		{2, "2026-01-12", "HR <hr@acme.example.com>", "Offer letter", "We are pleased to offer you the role."},
		{3, "2026-01-09", acmeTalent, "Acme interview", "Your interview is on 15 Jan 2026 at 10:00 AM IST."},
		{4, "2026-01-10", acmeTalent, "Acme online assessment invitation", "Please complete it."},
		{5, "2026-01-10", "Dee Park <dee@startup.example.com>", "Quick question", "Are you free for a call?"},
		{6, "2026-01-11", "Ann Lee <ann@acme.example.com>", "Re: Referral", "Sure, send me your CV."},
		{7, "2026-01-11", "Jane Doe via LinkedIn <messaging@linkedin.example.com>", "Jane just messaged you", "Hi Asha!"},
		{8, "2026-01-11", "Placement Cell <placement-cell@college.example.org>", "Shortlist for Acme interviews", "See the list."},
		{9, "2026-01-11", "Mail Delivery Subsystem <mailer-daemon@mail.example.net>", "Delivery Status Notification (Failure)", "Address not found."},
		{10, "2026-01-11", "Talent <talent@unknown.example.com>", "Your application", rejectionText},
		{11, "2026-01-11", "Talent <talent@unknown.example.com>", "Online assessment", "Test start: 16 Jan 2026, 05:00 PM IST"},
		{12, "2026-01-11", "Asha Rao <asha.rao@example.com>", "Application for SDE", "Please find my CV attached."},
		{13, "2026-01-11", "Kaggle <news@kaggle.example.com>", "Competition launch", "Join now."},
		{14, "2026-01-11", "Acme Careers <careers@acme.example.com>", "Application received", "We will review it."},
		{15, "2026-01-11", "Kayak Careers <careers@kayak.example.com>", "Your application", rejectionText}, // closes Kayak, so handled
	} {
		s.add(offcampus, m.uid, m.day, m.from, m.subject, m.body)
	}
	bpe(w, "mail", "poll", "offcampus")
	out, code := bpe(w, "mail", "pending")
	wantRows(t, "pending", strings.Split(strings.TrimSpace(out), "\n"),
		"offcampus:2 | offer | Acme | HR <hr@acme.example.com> | Offer letter | thread 1800002 | OFFER: tell the student now",
		"offcampus:1 | rejection | Acme | Acme Careers <careers@acme.example.com> | Your application | thread 1800001 | no single open application: close it by hand",
		"offcampus:3 | progress | Acme | Acme Talent <talent@acme.example.com> | Acme interview | thread 1800003 | slot 2026-01-15T10:00",
		"offcampus:4 | progress | Acme | Acme Talent <talent@acme.example.com> | Acme online assessment invitation | thread 1800004 | no date found: read it",
		"offcampus:5 | human-asks | ? | Dee Park <dee@startup.example.com> | Quick question | thread 1800005 | unknown sender: list it, log nothing",
		"offcampus:6 | human-asks | Acme | Ann Lee <ann@acme.example.com> | Re: Referral | thread 1800006 | draft a reply in its thread",
		"offcampus:7 | linkedin | - | Jane Doe via LinkedIn <messaging@linkedin.example.com> | Jane just messaged you | thread 1800007 | run the LinkedIn reply flow",
		"offcampus:8 | placecom | - | Placement Cell <placement-cell@college.example.org> | Shortlist for Acme interviews | thread 1800008 | run the on-campus sync",
		"offcampus:9 | bounce | - | Mail Delivery Subsystem <mailer-daemon@mail.example.net> | Delivery Status Notification (Failure) | thread 1800009 | retry another published address",
		"offcampus:10 | rejection | ? | Talent <talent@unknown.example.com> | Your application | thread 1800010 | unknown sender: list it, log nothing",
		"offcampus:11 | progress | ? | Talent <talent@unknown.example.com> | Online assessment | thread 1800011 | unknown sender: list it, log nothing")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
}

// threeAsks polls three questions from unknown senders, dated 10, 11 and 12 Jan.
func threeAsks(t *testing.T) world {
	t.Helper()
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	for i, day := range []string{"2026-01-10", "2026-01-11", "2026-01-12"} {
		s.add(offcampus, i+3, day, "Dee Park <dee@startup.example.com>", "Quick question", "Are you free for a call?")
	}
	bpe(w, "mail", "poll", "offcampus")
	return w
}

// pendingIDs is the id of each line of bpe mail pending.
func pendingIDs(t *testing.T, w world) []string {
	t.Helper()
	out, _ := bpe(w, "mail", "pending")
	var ids []string
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		id, _, _ := strings.Cut(l, " | ")
		ids = append(ids, id)
	}
	return ids
}

func TestHandledMailDropsOutOfPending(t *testing.T) {
	w := threeAsks(t)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"offcampus:3", "offcampus:4", "offcampus:99"}, "handled 2\n"},
		{[]string{"offcampus:3"}, "handled 0\n"},
	} {
		if out, code := bpe(w, append([]string{"mail", "handled"}, c.args...)...); out != c.want || code != 0 {
			t.Fatalf("handled %q: %q exit %d, want %q", c.args, out, code, c.want)
		}
	}
	wantRows(t, "pending", pendingIDs(t, w), "offcampus:5")
}

func TestHandledUptoADateHandlesOlderMail(t *testing.T) {
	w := threeAsks(t)
	if out, _ := bpe(w, "mail", "handled", "--upto", "2026-01-11"); out != "handled 1\n" {
		t.Fatalf("got %q", out)
	}
	wantRows(t, "pending", pendingIDs(t, w), "offcampus:4", "offcampus:5")
}

func TestShowPrintsTheMailAndAGmailLink(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	apply(t, w, "Acme", "SDE", "https://jobs.example.com/1", "submitted")
	s.add(offcampus, 9, "2026-01-10", acmeTalent, "Acme interview", "Your interview is on 15 Jan 2026 at 10:00 AM IST.")
	bpe(w, "mail", "poll", "offcampus")
	out, code := bpe(w, "mail", "show", "offcampus:9")
	want := "offcampus:9 | progress | Acme | Acme Talent <talent@acme.example.com> | Acme interview | 2026-01-10T04:30:00Z\n" +
		"Your interview is on 15 Jan 2026 at 10:00 AM IST.\n" +
		"https://mail.google.com/mail/u/?authuser=asha.rao@example.com#search/rfc822msgid%3A%3C9%40mail.example.com%3E\n"
	if out != want || code != 0 {
		t.Fatalf("got exit %d\n%s\nwant\n%s", code, out, want)
	}
	if out, code := bpe(w, "mail", "show", "offcampus:99"); out != "error: no mail offcampus:99\n" || code != 1 {
		t.Fatalf("unknown id: %q exit %d", out, code)
	}
}

func TestPendingShowsAQuestionMarkForAnOfferFromAnUnknownFirm(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	s.add(offcampus, 1, "2026-01-12", "HR <hr@unknown.example.com>", "Offer letter", "We are pleased to offer you the role.")
	bpe(w, "mail", "poll", "offcampus")
	want(t, w, "offcampus:1 | offer | ? | HR <hr@unknown.example.com> | Offer letter | thread 1800001 | OFFER: tell the student now", 0, "mail", "pending")
}
