package main

import (
	"bytes"
	"testing"
	"time"
)

// fakeWorld is a fresh profile folder and a clock stopped at 2026-01-15.
func fakeWorld(t *testing.T) world {
	return world{Profile: t.TempDir(), Now: func() time.Time { return time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC) }}
}

// bpe runs one command the way a user would and returns what it printed and its exit code.
func bpe(w world, args ...string) (string, int) {
	var out bytes.Buffer
	code := run(args, &out, w)
	return out.String(), code
}

func TestAddApplicationPrintsTheRow(t *testing.T) {
	w := fakeWorld(t)
	out, code := bpe(w, "add", "applications", "Acme", "SDE", "Pune", "https://jobs.example.com/1", "CV_Software", "submitted", "cold")
	if want := "added: 2026-01-15 | Acme | SDE | Pune | https://jobs.example.com/1 | CV_Software | submitted | cold\n"; out != want || code != 0 {
		t.Fatalf("got %q (exit %d), want %q (exit 0)", out, code, want)
	}
}
