package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// listed is one firm the student wrote down, with why.
type listed struct{ name, why string }

// firmSets is everything that decides a firm's state.
type firmSets struct {
	lists   map[string][]listed // "special", "closed", "B": profile/firms.md
	aliases map[string][]string // an alias's key -> the words of the name it stands for
}

var (
	notFirmChar   = regexp.MustCompile(`[^\p{L}\p{N}]+`)
	firmStopwords = map[string]bool{"the": true, "pvt": true, "private": true, "ltd": true, "limited": true, "llp": true,
		"inc": true, "co": true, "india": true, "group": true, "and": true}
)

// words is a firm name's lowercase words minus stopwords, as the words of
// the name it is an alias of when it is one.
func (s firmSets) words(name string) []string {
	var ws []string
	for _, x := range strings.Fields(notFirmChar.ReplaceAllString(strings.ToLower(name), " ")) {
		if !firmStopwords[x] {
			ws = append(ws, x)
		}
	}
	if a, ok := s.aliases[strings.Join(ws, "")]; ok {
		return a
	}
	return ws
}

// key is a firm's key: its words joined, so "JP MorganChase" and
// "JPMorgan Chase" are one key.
func (s firmSets) key(name string) string { return strings.Join(s.words(name), "") }

// firmSections maps each firms.md section heading to its list.
var firmSections = map[string]string{"closed": "closed", "b": "B", "special": "special", "aliases": "aliases"}

// loadFirmSets reads the firm lists file.
func loadFirmSets(w world) (firmSets, error) {
	b, err := readProfileFile(w.Profile, "firms.md")
	if err != nil {
		return firmSets{}, err
	}
	s, section := firmSets{lists: map[string][]listed{}, aliases: map[string][]string{}}, ""
	for i, line := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
		line = strings.TrimSpace(line)
		if h, ok := strings.CutPrefix(line, "## "); ok {
			if section, ok = firmSections[strings.ToLower(strings.TrimSpace(h))]; !ok {
				return firmSets{}, fmt.Errorf("firms.md line %d: unknown section %q; want closed, B, special or aliases", i+1, line)
			}
			continue
		}
		item, ok := strings.CutPrefix(line, "- ")
		if !ok || section == "" {
			continue // prose
		}
		name, why, ok := strings.Cut(item, ":")
		if !ok {
			return firmSets{}, fmt.Errorf("firms.md line %d: want - Name: reason", i+1)
		}
		s.lists[section] = append(s.lists[section], listed{strings.TrimSpace(name), strings.TrimSpace(why)})
	}
	for _, a := range s.lists["aliases"] { // after reading them all, so an alias never names an alias
		s.aliases[s.key(a.name)] = s.words(a.why)
	}
	return s, nil
}

// state is a firm's state and why.
func (s firmSets) state(name string) (string, string) {
	for _, st := range []string{"special", "closed", "B"} {
		for _, f := range s.lists[st] {
			if s.key(f.name) == s.key(name) {
				return st, f.why
			}
		}
	}
	return "C", "never on campus"
}

// firm prints one firm's state: bpe firm <name>.
func firm(w world, name string) string {
	if fi, err := os.Stat(w.Profile); err != nil || !fi.IsDir() {
		return "error: no profile/ folder here; run bpe from the project folder"
	}
	s, err := loadFirmSets(w)
	if err != nil {
		return "error: " + err.Error()
	}
	st, why := s.state(name)
	return st + ": " + why
}
