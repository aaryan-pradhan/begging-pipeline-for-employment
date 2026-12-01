package main

import (
	"fmt"
	"os"
	"strings"
)

// listed is one firm the student wrote down, with why.
type listed struct{ name, why string }

// firmSets is everything that decides a firm's state.
type firmSets struct {
	lists map[string][]listed // "special", "closed", "B": profile/firms.md
}

// firmSections maps each firms.md section heading to its list.
var firmSections = map[string]string{"closed": "closed", "b": "B", "special": "special", "aliases": "aliases"}

// loadFirmSets reads the firm lists file.
func loadFirmSets(w world) (firmSets, error) {
	b, err := readProfileFile(w.Profile, "firms.md")
	if err != nil {
		return firmSets{}, err
	}
	s, section := firmSets{lists: map[string][]listed{}}, ""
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
	return s, nil
}

// state is a firm's state and why.
func (s firmSets) state(name string) (string, string) {
	for _, st := range []string{"special", "closed", "B"} {
		for _, f := range s.lists[st] {
			if strings.EqualFold(f.name, name) {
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
