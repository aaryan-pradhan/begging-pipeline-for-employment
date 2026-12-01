package main

import (
	"strings"
	"testing"
)

// firmsWorld is fakeWorld with a firm lists file of made-up firms.
func firmsWorld(t *testing.T) world {
	w := fakeWorld(t)
	write(t, w, "firms.md", `# Firm lists

Prose above the first section is fine.

## closed
- Example Capital: rejected twice off-campus

## B
- Graviton: big HFT, branch-restricted
- JP Morgan Chase: quant role branch-restricted
- General Atlantic: growth equity
- Intel: hardware roles only
- Jane Street: puzzles first

## special
- Squarepoint: a friend refers me; no other route

## aliases
- JPMC: JP Morgan Chase
- J P Morgan: JP Morgan Chase
`)
	return w
}

// firmIs runs bpe firm <name> and wants exactly "<want>\n" and exit 0.
func firmIs(t *testing.T, w world, name, want string) {
	t.Helper()
	if out, code := bpe(w, "firm", name); out != want+"\n" || code != 0 {
		t.Errorf("bpe firm %q: got %q (exit %d), want %q (exit 0)", name, out, code, want)
	}
}

func TestFirmListsGiveStateAndReason(t *testing.T) {
	w := firmsWorld(t)
	firmIs(t, w, "Example Capital", "closed: rejected twice off-campus")
	firmIs(t, w, "Graviton", "B: big HFT, branch-restricted")
	firmIs(t, w, "Squarepoint", "special: a friend refers me; no other route")
}

func TestOneFirmWrittenManyWaysIsOneFirm(t *testing.T) {
	w := firmsWorld(t)
	for _, name := range []string{"JPMC", "J P Morgan", "JP MorganChase", "JPMorgan Chase", "jp morgan chase"} {
		firmIs(t, w, name, "B: quant role branch-restricted")
	}
	firmIs(t, w, "Example Capital Pvt. Ltd.", "closed: rejected twice off-campus")
	firmIs(t, w, "The Graviton Group", "B: big HFT, branch-restricted")
}

func TestNamesMatchOnWordPrefixOrADistinctiveFirstWord(t *testing.T) {
	w := firmsWorld(t)
	firmIs(t, w, "Graviton Research Capital", "B: big HFT, branch-restricted") // the listed name's words lead
	firmIs(t, w, "Example", "closed: rejected twice off-campus")               // the asked name's words lead
	firmIs(t, w, "Squarepoint Tokyo", "special: a friend refers me; no other route")
	firmIs(t, w, "General Mills", "C: never on campus")        // a generic first word
	firmIs(t, w, "Jane Doe Bakery", "C: never on campus")      // a first word under 5 chars
	firmIs(t, w, "Intelligence Factory", "C: never on campus") // a short name never absorbs a longer different one
}

func TestFirmListsRefuseAnUnknownSection(t *testing.T) {
	w := firmsWorld(t)
	write(t, w, "firms.md", "## priority\n- Acme Labs: hires every year\n")
	if out, code := bpe(w, "firm", "Acme Labs"); !strings.HasPrefix(out, "error: firms.md line 1: unknown section") || code != 1 {
		t.Fatalf("got %q (exit %d), want an unknown-section error (exit 1)", out, code)
	}
}
