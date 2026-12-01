package main

import (
	"database/sql"
	"testing"
)

// logSends writes sends straight into the store: channel, firm, sent_at
// and result triples-plus-one, as plug-ins and bpe review sent leave them.
func logSends(t *testing.T, w world, rows ...[4]string) {
	t.Helper()
	db, err := sql.Open("sqlite", w.Profile+"/bpe.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, r := range rows {
		if _, err := db.Exec("INSERT INTO sends (channel, firm, sent_at, result) VALUES (?, ?, ?, ?)", r[0], r[1], r[2], r[3]); err != nil {
			t.Fatal(err)
		}
	}
}

// today is the fake world's clock as the store writes it.
const today = "2026-01-15 09:00:00"

func TestCapsOnAFreshStore(t *testing.T) {
	want(t, cvWorld(t), "firms 0/20\ninvite 0/20\ndm 0/40\nemail 0/15", 0, "caps")
}

func TestCapsCountTodaysSendsByChannel(t *testing.T) {
	w := cvWorld(t)
	logSends(t, w,
		[4]string{"invite", "Acme", today, "sent"},
		[4]string{"dm", "Acme", today, "sent"},
		[4]string{"dm", "Beta", today, "sent"},
		[4]string{"inmail", "Beta", today, "sent"},
		[4]string{"dm", "Old", "2025-12-30 11:00:00", "sent"},
		[4]string{"email", "Old", today, "sent"},
		[4]string{"form", "Gamma", today, "sent"},
		[4]string{"campus", "Delta", today, "sent"},
	)
	want(t, w, "firms 2/20\ninvite 1/20\ndm 3/40\nemail 1/15", 0, "caps")
}

func TestCapsCountAFailedSend(t *testing.T) {
	w := cvWorld(t)
	logSends(t, w, [4]string{"email", "Acme", today, "failed: 535 bad login"})
	want(t, w, "firms 1/20\ninvite 0/20\ndm 0/40\nemail 1/15", 0, "caps")
}

func TestCapsSetsOneLimit(t *testing.T) {
	w := cvWorld(t)
	logSends(t, w, [4]string{"email", "Acme", today, "sent"})
	want(t, w, "firms 1/20\ninvite 0/20\ndm 0/40\nemail 1/10", 0, "caps", "email", "10")
	want(t, w, "firms 1/20\ninvite 0/20\ndm 0/40\nemail 1/10", 0, "caps")
}

func TestCapsRefusesAnUnknownLimit(t *testing.T) {
	w := cvWorld(t)
	want(t, w, "error: no limit foo; want firms, invite, dm or email", 1, "caps", "foo", "3")
	want(t, w, "firms 0/20\ninvite 0/20\ndm 0/40\nemail 0/15", 0, "caps")
}

func TestCapsRefusesABadNumber(t *testing.T) {
	w := cvWorld(t)
	for _, n := range []string{"abc", "-1", "2.5"} {
		want(t, w, "error: a limit is a whole number, 0 or more", 1, "caps", "email", n)
	}
	want(t, w, "firms 0/20\ninvite 0/20\ndm 0/40\nemail 0/0", 0, "caps", "email", "0")
}

func TestCapsCountAFirmOnceWhateverItsCase(t *testing.T) {
	w := cvWorld(t)
	logSends(t, w, [4]string{"dm", "Zeta Capital", today, "sent"}, [4]string{"email", "zeta capital", today, "sent"})
	want(t, w, "firms 1/20\ninvite 0/20\ndm 1/40\nemail 1/15", 0, "caps")
}
