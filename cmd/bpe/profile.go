package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// details reads profile/details.toml into a map from field to value, where
// a field under [section] is "section.field".
// ponytail: a TOML subset (key = "string", key = 'literal', bare values,
// [section], # comments); add arrays or multi-line strings when a field needs one.
func details(profile string) (map[string]string, error) {
	b, err := os.ReadFile(filepath.Join(profile, "details.toml"))
	if err != nil {
		return nil, errors.New("no details.toml in profile/; copy it from example-profile/")
	}
	m, section := map[string]string{}, ""
	for i, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' {
			continue
		}
		if line[0] == '[' && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1:len(line)-1]) + "."
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		v, ok2 := tomlValue(strings.TrimSpace(val))
		if !ok || !ok2 {
			return nil, fmt.Errorf("details.toml line %d: want field = \"value\"", i+1)
		}
		m[section+strings.TrimSpace(key)] = v
	}
	return m, nil
}

// tomlValue reads one value and an optional trailing # comment.
func tomlValue(s string) (string, bool) {
	var v, rest string
	switch {
	case strings.HasPrefix(s, `"`):
		q, err := strconv.QuotedPrefix(s)
		if err != nil {
			return "", false
		}
		v, _ = strconv.Unquote(q)
		rest = s[len(q):]
	case strings.HasPrefix(s, "'"):
		end := strings.IndexByte(s[1:], '\'')
		if end < 0 {
			return "", false
		}
		v, rest = s[1:end+1], s[end+2:]
	default:
		v, _, _ = strings.Cut(s, "#")
		return strings.TrimSpace(v), true
	}
	rest = strings.TrimSpace(rest)
	return v, rest == "" || rest[0] == '#'
}

// get prints one field from details.toml.
func get(profile, field string) string {
	d, err := details(profile)
	if err != nil {
		return "error: " + err.Error()
	}
	v, ok := d[field]
	if !ok {
		return "error: no field " + field + " in details.toml"
	}
	if v == "" {
		return "error: " + field + " is empty in details.toml"
	}
	return v
}

// saved is one line of answers.md: "- <question>: <answer>".
type saved struct{ q, a string }

// answers reads every saved answer from profile/answers.md. Lines that
// don't start with "- " (headings, comments) are not answers.
func answers(profile string) ([]saved, error) {
	b, err := os.ReadFile(filepath.Join(profile, "answers.md"))
	if err != nil {
		return nil, errors.New("no answers.md in profile/; copy it from example-profile/")
	}
	var s []saved
	for _, line := range strings.Split(string(b), "\n") {
		if q, a, ok := strings.Cut(strings.TrimPrefix(line, "- "), ": "); ok && strings.HasPrefix(line, "- ") {
			s = append(s, saved{q, strings.TrimSpace(a)})
		}
	}
	return s, nil
}

// answer prints the saved answer whose question contains the topic, the
// shortest such question winning as the closest wording.
func answer(profile, topic string) string {
	s, err := answers(profile)
	if err != nil {
		return "error: " + err.Error()
	}
	best, t := -1, strings.ToLower(topic)
	for i, x := range s {
		if strings.Contains(strings.ToLower(x.q), t) && (best < 0 || len(x.q) < len(s[best].q)) {
			best = i
		}
	}
	if best < 0 {
		return "error: no answer for " + topic
	}
	return "- " + s[best].q + ": " + s[best].a
}

var newlines = regexp.MustCompile(`\s*\n\s*`)

// addAnswer saves an answer to answers.md on one line, replacing the line
// of an existing answer to the same question (ignoring case) in place.
func addAnswer(profile, question, ans string) string {
	q, a := strings.TrimSpace(newlines.ReplaceAllString(question, " ")), strings.TrimSpace(newlines.ReplaceAllString(ans, " "))
	if strings.Contains(q, ": ") {
		return `error: a question can't contain ": "`
	}
	path := filepath.Join(profile, "answers.md")
	b, err := os.ReadFile(path)
	if err != nil {
		return "error: no answers.md in profile/; copy it from example-profile/"
	}
	lines, line := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n"), "- "+q+": "+a
	i := slices.IndexFunc(lines, func(l string) bool {
		old, _, ok := strings.Cut(strings.TrimPrefix(l, "- "), ": ")
		return ok && strings.HasPrefix(l, "- ") && strings.EqualFold(old, q)
	})
	if i < 0 {
		lines = append(lines, line)
	} else {
		lines[i] = line
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		return "error: " + err.Error()
	}
	return "answer: " + q
}

var (
	wordRE    = regexp.MustCompile(`[a-z0-9]+`)
	stopwords = map[string]bool{"the": true, "of": true, "your": true, "you": true, "do": true, "have": true, "in": true, "on": true, "for": true, "to": true, "and": true, "or": true, "a": true}
)

// words is the set of a text's lowercase words, without stopwords.
func words(s string) map[string]bool {
	w := map[string]bool{}
	for _, x := range wordRE.FindAllString(strings.ToLower(s), -1) {
		if !stopwords[x] {
			w[x] = true
		}
	}
	return w
}

// answerMap prints JSON {label: answer|null} for form field labels. A
// label gets the saved answer whose question words it covers best, at
// least half; a tie goes to the closest wording (fewest differing words).
func answerMap(profile string, labels []string) string {
	s, err := answers(profile)
	if err != nil {
		return "error: " + err.Error()
	}
	m := map[string]*string{}
	for _, l := range labels {
		lw, bestCover, bestDiff := words(l), 0.0, 0
		m[l] = nil
		for i, x := range s {
			qw, common := words(x.q), 0
			if len(qw) == 0 {
				continue
			}
			for w := range lw {
				if qw[w] {
					common++
				}
			}
			cover, diff := float64(common)/float64(len(qw)), len(lw)+len(qw)-2*common
			if cover >= 0.5 && (m[l] == nil || cover > bestCover || cover == bestCover && diff < bestDiff) {
				m[l], bestCover, bestDiff = &s[i].a, cover, diff
			}
		}
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "error: " + err.Error()
	}
	return string(b)
}

const noPdftotext = "error: pdftotext is missing; install it with brew install poppler (macOS) or sudo apt install poppler-utils (Linux)"

// setup prepares the profile: it extracts each CV PDF's text with
// pdftotext into a .txt beside it. Failures print first.
func setup(w world) string {
	if _, err := exec.LookPath(w.Pdftotext); err != nil {
		return noPdftotext
	}
	pdfs, _ := filepath.Glob(filepath.Join(w.Profile, "cv", "*.pdf"))
	if len(pdfs) == 0 {
		return "error: no CV PDFs in profile/cv/"
	}
	var fails, done []string
	for _, pdf := range pdfs {
		txt := strings.TrimSuffix(pdf, ".pdf") + ".txt"
		rel, _ := filepath.Rel(w.Profile, txt)
		if b, err := exec.Command(w.Pdftotext, "-layout", pdf, txt).CombinedOutput(); err != nil {
			fails = append(fails, "error: "+filepath.ToSlash(rel)+": "+strings.TrimSpace(string(b)+" "+err.Error()))
		} else {
			done = append(done, "extracted: "+filepath.ToSlash(rel))
		}
	}
	return strings.Join(append(fails, done...), "\n")
}
