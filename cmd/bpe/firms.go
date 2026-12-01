package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/aaryan-pradhan/begging-pipeline-for-employment/store"
)

// listed is one firm the student wrote down, with why.
type listed struct{ name, why string }

// firmSets is everything that decides a firm's state.
type firmSets struct {
	lists   map[string][]listed // "special", "closed", "campus", "B": profile/firms.md, then the store's applications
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

// genericFirst are first words too common to tell two firms apart.
var genericFirst = map[string]bool{"general": true, "global": true, "capital": true, "first": true, "united": true,
	"national": true, "international": true, "american": true, "indian": true, "quant": true}

// same says whether two names are one firm: equal keys, one name's words a
// prefix of the other's ("Graviton" and "Graviton Research Capital"), or a
// shared first word of 5+ letters that isn't generic ("Edelweiss Tokyo" and
// "Edelweiss Global Markets").
func (s firmSets) same(a, b string) bool {
	wa, wb := s.words(a), s.words(b)
	if len(wa) == 0 || len(wb) == 0 {
		return false
	}
	n := min(len(wa), len(wb))
	return strings.Join(wa, "") == strings.Join(wb, "") || slices.Equal(wa[:n], wb[:n]) ||
		wa[0] == wb[0] && utf8.RuneCountInString(wa[0]) >= 5 && !genericFirst[wa[0]]
}

// key is a firm's key: its words joined, so "JP MorganChase" and
// "JPMorgan Chase" are one key.
func (s firmSets) key(name string) string { return strings.Join(s.words(name), "") }

// firmSections maps each firms.md section heading to its list.
var firmSections = map[string]string{"closed": "closed", "b": "B", "special": "special", "aliases": "aliases"}

// loadFirmSets reads the firm lists file and the store's applications.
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
	apps, err := store.Applications(filepath.Join(w.Profile, "bpe.db"))
	if err != nil {
		return firmSets{}, err
	}
	for _, a := range apps {
		rejected := a.Status == "closed" && strings.HasPrefix(strings.ToLower(a.Note), "rejected")
		switch {
		case a.Channel == "off" && rejected:
			s.lists["closed"] = append(s.lists["closed"], listed{a.Firm, "off-campus closed:" + a.Note})
		case a.Channel != "campus":
		case rejected:
			s.lists["closed"] = append(s.lists["closed"], listed{a.Firm, "campus closed:" + a.Note})
		case strings.Contains(strings.ToLower(a.Note), "not shortlisted"):
			s.lists["B"] = append(s.lists["B"], listed{a.Firm, "campus: not shortlisted"})
		default:
			s.lists["campus"] = append(s.lists["campus"], listed{a.Firm, "campus application: " + a.Role})
		}
	}
	return s, nil
}

// state is a firm's state and why.
func (s firmSets) state(name string) (string, string) {
	for _, st := range []string{"special", "closed", "campus", "B"} {
		for _, f := range s.lists[st] {
			if s.same(f.name, name) {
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
