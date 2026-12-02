package main

import (
	"slices"
	"strings"
	"testing"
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
