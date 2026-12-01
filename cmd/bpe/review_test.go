package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
