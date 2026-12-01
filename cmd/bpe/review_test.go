package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// draft saves text to a file of its own and returns its path.
func draft(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "draft.txt")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// want runs one command and wants exactly out (plus a newline) and code.
func want(t *testing.T, w world, out string, code int, args ...string) {
	t.Helper()
	if got, c := bpe(w, args...); got != out+"\n" || c != code {
		t.Fatalf("bpe %q: got %q (exit %d), want %q (exit %d)", args, got, c, out+"\n", code)
	}
}

// ann is a fake cold-email contact.
const ann = "Ann Lee <ann@zeta.example.com>"

func TestReviewAddQueuesACleanDraft(t *testing.T) {
	w := cvWorld(t)
	want(t, w, "review 1 pending", 0, "review", "add", "email", "Zeta Capital", ann, "CV_Quant", "runs a vol fund", draft(t, goodEmail))
	if got := query(t, w, "SELECT channel, firm, person, cv, why, status, draft = text FROM reviews"); len(got) != 1 ||
		got[0] != "email | Zeta Capital | "+ann+" | CV_Quant | runs a vol fund | pending | 1" {
		t.Fatalf("reviews: %q", got)
	}
}

// noReviews wants the queue empty.
func noReviews(t *testing.T, w world) {
	t.Helper()
	if got := query(t, w, "SELECT id FROM reviews"); len(got) != 0 {
		t.Fatalf("queued %q, want nothing", got)
	}
}

func TestReviewAddRefusesADraftThatFailsTheChecks(t *testing.T) {
	w := cvWorld(t)
	bad := strings.Replace(goodEmail, "Hi Ann,", "Hi <First name>,", 1)
	want(t, w, "error: placeholder: <First name>", 1, "review", "add", "email", "Zeta Capital", ann, "CV_Quant", "x", draft(t, bad))
	noReviews(t, w)
}

func TestReviewAddRefusesAnEmailWithoutACV(t *testing.T) {
	w := cvWorld(t)
	want(t, w, "error: email without a CV", 1, "review", "add", "email", "Zeta Capital", ann, "-", "x", draft(t, goodEmail))
	noReviews(t, w)
}

func TestReviewAddRefusesAClosedFirm(t *testing.T) {
	w := cvWorld(t)
	want(t, w, "error: firm closed: rejected twice off-campus", 1, "review", "add", "dm", "Example Capital", "Bo Chen", "-", "x", draft(t, goodDM))
	noReviews(t, w)
}

func TestReviewAddPassesOnMsgChecksOwnErrors(t *testing.T) {
	w := cvWorld(t)
	for _, c := range []struct{ channel, firm, file, want string }{
		{"fax", "Zeta", draft(t, goodDM), "error: no channel fax; want email, dm, inmail, invite, reply, form or campus"},
		{"dm", "-", draft(t, goodDM), "error: - skips the firm gate only for a reply; name the firm"},
		{"dm", "Zeta", filepath.Join(t.TempDir(), "gone.txt"), "error: open "},
	} {
		out, code := bpe(w, "review", "add", c.channel, c.firm, "Bo Chen", "-", "x", c.file)
		if !strings.HasPrefix(out, c.want) || strings.Count(out, "\n") != 1 || code != 1 {
			t.Errorf("%s %s: got %q (exit %d), want %q… (exit 1)", c.channel, c.firm, out, code, c.want)
		}
	}
	noReviews(t, w)
}

func TestReviewAddWithTheWrongNumberOfWordsPrintsUsage(t *testing.T) {
	w := cvWorld(t)
	for _, args := range [][]string{{"review", "add", "dm", "Zeta", "Bo", "-", "x"}, {"review", "add", "dm", "Zeta", "Bo", "-", "x", "f", "extra"}} {
		if out, code := bpe(w, args...); !strings.HasPrefix(out, "usage:") || code != 2 {
			t.Errorf("%q: got %q (exit %d), want usage (exit 2)", args, out, code)
		}
	}
}

// queue puts the email to Ann (review 1) and a DM to Bo at Beta (review 2) in the queue.
func queue(t *testing.T, w world) {
	t.Helper()
	want(t, w, "review 1 pending", 0, "review", "add", "email", "Zeta Capital", ann, "CV_Quant", "runs a vol fund", draft(t, goodEmail))
	want(t, w, "review 2 pending", 0, "review", "add", "dm", "Beta", "Bo Chen", "-", "alum, desk lead", draft(t, goodDM))
}

func TestReviewWithNothingPendingPrintsZero(t *testing.T) {
	want(t, cvWorld(t), "0", 0, "review")
}

func TestReviewListsPendingDraftsWrappedAt80(t *testing.T) {
	w := cvWorld(t)
	queue(t, w)
	want(t, w, `[1] Ann Lee <ann@zeta.example.com> · Zeta Capital · email · CV_Quant
    why: runs a vol fund

Subject: Full-time quant role - Asha Rao (can start now)

Hi Ann,

I build trading research tools. My backtest of a momentum strategy on Asian
venues returned 12.4% a year at a 3.4 Sharpe.

Are you hiring a junior quant researcher this year? My CV is attached.

Asha

[2] Bo Chen · Beta · dm
    why: alum, desk lead

Hi Ann, I saw your post on the vol desk. Are you hiring this year? Happy to
share my CV.`, 0, "review")
}

func TestReviewKeepsAWordLongerThan80Whole(t *testing.T) {
	w := cvWorld(t)
	url := "https://jobs.example.com/" + strings.Repeat("a", 80)
	want(t, w, "review 1 pending", 0, "review", "add", "dm", "Beta", "Bo Chen", "-", "x", draft(t, "Hi Bo, is this role open? "+url+" Thanks."))
	want(t, w, "[1] Bo Chen · Beta · dm\n    why: x\n\nHi Bo, is this role open?\n"+url+"\nThanks.", 0, "review")
}

// rows is the reviews table as "id status" lines, oldest first.
func rows(t *testing.T, w world) string {
	t.Helper()
	return strings.Join(query(t, w, "SELECT id || ' ' || status FROM reviews ORDER BY id"), ", ")
}

func TestReviewEditRefusesAnEditThatFailsTheChecks(t *testing.T) {
	w := cvWorld(t)
	queue(t, w)
	bad := strings.Replace(goodEmail, "Hi Ann,", "Hi <First name>,", 1)
	want(t, w, "error: placeholder: <First name>", 1, "review", "edit", "1", draft(t, bad))
	if got := query(t, w, "SELECT status, text = draft FROM reviews WHERE id = 1"); got[0] != "pending | 1" {
		t.Fatalf("review 1: %q", got)
	}
}

func TestReviewEditKeepsTheDraftAndStaysPending(t *testing.T) {
	w := cvWorld(t)
	queue(t, w)
	edited := strings.Replace(goodEmail, "Hi Ann,", "Hi Ann and Bo,", 1)
	want(t, w, "review 1 pending (edited)", 0, "review", "edit", "1", draft(t, edited))
	if got := query(t, w, "SELECT status, draft, text FROM reviews WHERE id = 1"); got[0] != "pending | "+goodEmail+" | "+edited {
		t.Fatalf("review 1: %q", got)
	}
}

func TestReviewApproveAndDrop(t *testing.T) {
	w := cvWorld(t)
	queue(t, w)
	want(t, w, "review 1 approved", 0, "review", "approve", "1")
	want(t, w, "review 2 dropped", 0, "review", "drop", "2")
	want(t, w, "error: review 2 is dropped\nerror: no review 9", 1, "review", "approve", "2", "9")
	if got := rows(t, w); got != "1 approved, 2 dropped" {
		t.Fatalf("reviews: %s", got)
	}
}

func TestReviewApprovesSeveralAtOnce(t *testing.T) {
	w := cvWorld(t)
	queue(t, w)
	want(t, w, "review 1 approved\nreview 2 approved", 0, "review", "approve", "1", "2")
}

func TestReviewApproveOfANonNumberIsNoReview(t *testing.T) {
	w := cvWorld(t)
	queue(t, w)
	want(t, w, "error: no review x", 1, "review", "approve", "x")
}

func TestReviewEditOfAnApprovedRowIsRefused(t *testing.T) {
	w := cvWorld(t)
	queue(t, w)
	want(t, w, "review 1 approved", 0, "review", "approve", "1")
	want(t, w, "error: review 1 is approved", 1, "review", "edit", "1", draft(t, goodEmail))
}

func TestReviewUnknownCommandFailsClosed(t *testing.T) {
	w := cvWorld(t)
	queue(t, w)
	want(t, w, "error: no review command show", 1, "review", "show", "2")
	if got := rows(t, w); got != "1 pending, 2 pending" {
		t.Fatalf("reviews: %s", got)
	}
}

// sends is the sends table as "channel | firm | review | result" lines.
func sends(t *testing.T, w world) []string {
	t.Helper()
	return query(t, w, "SELECT channel, firm, review_id, result FROM sends ORDER BY id")
}

func TestReviewSentLogsASend(t *testing.T) {
	w := cvWorld(t)
	queue(t, w)
	want(t, w, "review 2 approved", 0, "review", "approve", "2")
	want(t, w, "review 2 sent", 0, "review", "sent", "2")
	if got := sends(t, w); len(got) != 1 || got[0] != "dm | Beta | 2 | sent" {
		t.Fatalf("sends: %q", got)
	}
	if got := rows(t, w); got != "1 pending, 2 sent" {
		t.Fatalf("reviews: %s", got)
	}
}

func TestReviewFailedLogsAFailedSendWithWhy(t *testing.T) {
	w := cvWorld(t)
	queue(t, w)
	want(t, w, "review 1 approved", 0, "review", "approve", "1")
	want(t, w, "review 1 failed", 0, "review", "failed", "1", "bounced")
	if got := sends(t, w); len(got) != 1 || got[0] != "email | Zeta Capital | 1 | failed: bounced" {
		t.Fatalf("sends: %q", got)
	}
}

func TestReviewSentNeedsAnApprovedRow(t *testing.T) {
	w := cvWorld(t)
	queue(t, w)
	want(t, w, "review 2 dropped", 0, "review", "drop", "2")
	want(t, w, "error: review 2 is dropped, not approved", 1, "review", "sent", "2")
	want(t, w, "error: review 1 is pending, not approved", 1, "review", "sent", "1")
	if got := sends(t, w); len(got) != 0 {
		t.Fatalf("sends: %q", got)
	}
}

func TestReviewDayShowsDraftAndFinalOnlyWhereTheyDiffer(t *testing.T) {
	w := cvWorld(t)
	want(t, w, "review 1 pending", 0, "review", "add", "dm", "Beta", "Bo Chen", "-", "x", draft(t, "Hi Bo,\nis the desk hiring?"))
	want(t, w, "review 2 pending", 0, "review", "add", "dm", "Gamma", "Cy Diaz", "-", "x", draft(t, "Hi Cy,\nare you hiring?"))
	want(t, w, "review 3 pending", 0, "review", "add", "dm", "Delta", "Di Eng", "-", "x", draft(t, "Hi Di, is your team hiring?"))
	want(t, w, "review 1 pending (edited)", 0, "review", "edit", "1", draft(t, "Hi Bo,\nis your desk hiring a junior?"))
	want(t, w, "review 1 approved", 0, "review", "approve", "1")
	want(t, w, "review 1 failed", 0, "review", "failed", "1", "no reply box")
	want(t, w, "review 2 dropped", 0, "review", "drop", "2")
	want(t, w, `[1] failed · Bo Chen · Beta · dm
    draft: Hi Bo, is the desk hiring?
    final: Hi Bo, is your desk hiring a junior?
[2] dropped · Cy Diaz · Gamma · dm
    text: Hi Cy, are you hiring?`, 0, "review", "day")
}

func TestReviewDayWithNoneThatDayPrintsZero(t *testing.T) {
	w := cvWorld(t)
	queue(t, w)
	want(t, w, "review 2 dropped", 0, "review", "drop", "2")
	want(t, w, "0", 0, "review", "day", "2026-01-14")
}

func TestEveryReviewWriteBacksUpTheStore(t *testing.T) {
	w, git := profileRepo(t)
	bpe(w, "setup")
	start, _ := strconv.Atoi(git("rev-list", "--count", "HEAD"))
	dm := draft(t, goodDM)
	for i, args := range [][]string{
		{"review", "add", "dm", "Beta", "Bo Chen", "-", "x", dm},
		{"review", "add", "dm", "Gamma", "Cy Diaz", "-", "x", dm},
		{"review", "add", "dm", "Delta", "Di Eng", "-", "x", dm},
		{"review", "edit", "1", draft(t, "Hi Bo, is your desk hiring a junior?")},
		{"review", "approve", "1", "2"},
		{"review", "drop", "3"},
		{"review", "sent", "1"},
		{"review", "failed", "2", "no reply box"},
	} {
		if out, code := bpe(w, args...); code != 0 || strings.Contains(out, "warning") {
			t.Fatalf("%q: got %q (exit %d)", args, out, code)
		}
		if n := git("rev-list", "--count", "HEAD"); n != strconv.Itoa(start+i+1) {
			t.Fatalf("after %q: commits = %s, want %d", args, n, start+i+1)
		}
	}
	if dirty := git("status", "--porcelain"); dirty != "" {
		t.Fatalf("status = %q, want bpe.db committed", dirty)
	}
}

func TestReviewDayGoesByTheDayAReviewWasHandled(t *testing.T) {
	w := cvWorld(t)
	queue(t, w)
	w.Now = func() time.Time { return time.Date(2026, 1, 16, 10, 0, 0, 0, time.UTC) }
	want(t, w, "review 2 dropped", 0, "review", "drop", "2")
	want(t, w, "[2] dropped · Bo Chen · Beta · dm\n    text: "+goodDM, 0, "review", "day")
	want(t, w, "0", 0, "review", "day", "2026-01-15")
}
