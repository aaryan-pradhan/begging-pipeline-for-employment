package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var errNoDetails = errors.New("no details.toml in profile/; copy it from example-profile/")

// details reads profile/details.toml into a map from field to value, where
// a field under [section] is "section.field".
// ponytail: a TOML subset (key = "string", key = 'literal', bare values,
// [section], # comments); add arrays or multi-line strings when a field needs one.
func details(profile string) (map[string]string, error) {
	b, err := os.ReadFile(filepath.Join(profile, "details.toml"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errNoDetails
	}
	if err != nil {
		return nil, fmt.Errorf("details.toml can't be read: %w", err)
	}
	m, section := map[string]string{}, ""
	for i, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' {
			continue
		}
		if h, _, _ := strings.Cut(line, "#"); strings.HasPrefix(h, "[") && strings.HasSuffix(strings.TrimSpace(h), "]") {
			h = strings.TrimSpace(h)
			section = strings.TrimSpace(h[1:len(h)-1]) + "."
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
type saved struct{ question, answer string }

var errNoAnswers = errors.New("no answers.md in profile/; copy it from example-profile/")

// parseAnswer reads one line of answers.md. Lines that don't start with
// "- " (headings, comments) are not answers.
func parseAnswer(line string) (saved, bool) {
	q, a, ok := strings.Cut(strings.TrimPrefix(line, "- "), ": ")
	return saved{q, strings.TrimSpace(a)}, ok && strings.HasPrefix(line, "- ")
}

// answers reads every saved answer from profile/answers.md.
func answers(profile string) ([]saved, error) {
	b, err := os.ReadFile(filepath.Join(profile, "answers.md"))
	if err != nil {
		return nil, errNoAnswers
	}
	var s []saved
	for _, line := range strings.Split(string(b), "\n") {
		if x, ok := parseAnswer(line); ok {
			s = append(s, x)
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
	best, t := -1, strings.ToLower(strings.TrimSpace(topic))
	for i, x := range s {
		if t != "" && strings.Contains(strings.ToLower(x.question), t) && (best < 0 || len(x.question) < len(s[best].question)) {
			best = i
		}
	}
	if best < 0 {
		return "error: no answer for " + topic
	}
	return "- " + s[best].question + ": " + s[best].answer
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
		return "error: " + errNoAnswers.Error()
	}
	var lines []string
	if text := strings.TrimSuffix(string(b), "\n"); text != "" {
		lines = strings.Split(text, "\n")
	}
	line := "- " + q + ": " + a
	i := slices.IndexFunc(lines, func(l string) bool {
		old, ok := parseAnswer(l)
		return ok && strings.EqualFold(old.question, q)
	})
	if i < 0 {
		lines = append(lines, line)
	} else {
		lines[i] = line
	}
	// Write a copy, then swap it in, so a crash mid-write can't empty the file.
	if err := os.WriteFile(path+".tmp", []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		return "error: " + err.Error()
	}
	if err := os.Rename(path+".tmp", path); err != nil {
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
	set := map[string]bool{}
	for _, x := range wordRE.FindAllString(strings.ToLower(s), -1) {
		if !stopwords[x] {
			set[x] = true
		}
	}
	return set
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
		labelWords, bestCover, bestDiff := words(l), 0.0, 0
		m[l] = nil
		for i, x := range s {
			questionWords, common := words(x.question), 0
			if len(questionWords) == 0 {
				continue
			}
			for word := range labelWords {
				if questionWords[word] {
					common++
				}
			}
			cover, diff := float64(common)/float64(len(questionWords)), len(labelWords)+len(questionWords)-2*common
			if cover >= 0.5 && (m[l] == nil || cover > bestCover || cover == bestCover && diff < bestDiff) {
				m[l], bestCover, bestDiff = &s[i].answer, cover, diff
			}
		}
	}
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false) // keep "R&D" readable, not "R\u0026D"
	if err := enc.Encode(m); err != nil {
		return "error: " + err.Error()
	}
	return strings.TrimSuffix(b.String(), "\n")
}

const (
	noPdftotext = "error: pdftotext is missing; install it with brew install poppler (macOS) or sudo apt install poppler-utils (Linux)"
	noCVs       = "error: no CV PDFs in profile/cv/"
)

// cvs lists the CV PDFs in profile/cv/ (.pdf in any case); each one's
// text goes beside it.
func cvs(profile string) []string {
	files, _ := filepath.Glob(filepath.Join(profile, "cv", "*"))
	return slices.DeleteFunc(files, func(f string) bool { return !strings.EqualFold(filepath.Ext(f), ".pdf") })
}

// textOf is where a CV PDF's extracted text lives.
func textOf(pdf string) string { return strings.TrimSuffix(pdf, filepath.Ext(pdf)) + ".txt" }

// setup prepares the profile: it extracts each CV PDF's text with
// pdftotext into a .txt beside it. Failures print first.
func setup(w world) string {
	if _, err := exec.LookPath(w.Pdftotext); err != nil {
		return noPdftotext
	}
	pdfs := cvs(w.Profile)
	if len(pdfs) == 0 {
		return noCVs
	}
	var fails, done []string
	for _, pdf := range pdfs {
		txt := textOf(pdf)
		rel, _ := filepath.Rel(w.Profile, txt)
		if b, err := exec.Command(w.Pdftotext, "-layout", pdf, txt).CombinedOutput(); err != nil {
			fails = append(fails, "error: "+filepath.ToSlash(rel)+": "+strings.TrimSpace(string(b)+" "+err.Error()))
		} else {
			done = append(done, "extracted: "+filepath.ToSlash(rel))
		}
	}
	return strings.Join(append(fails, done...), "\n")
}

// required are the details.toml fields every student fills in, and
// secretKeys the secrets.env keys: one mail app password per account.
var (
	required   = []string{"name", "phone", "dob", "cgpa", "degree", "roll", "college", "city", "timezone", "emails.offcampus", "emails.campus", "emails.placement"}
	secretKeys = []string{"MAIL_PASSWORD_OFFCAMPUS", "MAIL_PASSWORD_CAMPUS", "MAIL_PASSWORD_PLACEMENT"}
)

// secrets reads profile/secrets.env, the only place secrets live: one
// KEY=value per line, as a shell env file has them (# comments, an
// optional "export ", values optionally in quotes).
func secrets(profile string) (map[string]string, error) {
	b, err := os.ReadFile(filepath.Join(profile, "secrets.env"))
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || strings.HasPrefix(k, "#") {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		}
		m[strings.TrimSpace(strings.TrimPrefix(k, "export "))] = v
	}
	return m, nil
}

// setupProblems is one plain error line per thing missing from the
// student's setup.
func setupProblems(w world) []string {
	var p []string
	if _, err := exec.LookPath(w.Pdftotext); err != nil {
		p = append(p, noPdftotext)
	}
	if fi, err := os.Stat(w.Profile); err != nil || !fi.IsDir() {
		return append(p, "error: no profile/ folder; copy example-profile/ to profile/ and fill it in")
	}
	for _, f := range []string{"details.toml", "answers.md", "stories.md", "lessons.md", "firms.md", "secrets.env"} {
		if _, err := os.Stat(filepath.Join(w.Profile, f)); err != nil {
			p = append(p, "error: profile/"+f+" is missing; copy it from example-profile/ and fill it in")
		}
	}
	if d, err := details(w.Profile); err == nil {
		for _, f := range required {
			if v, ok := d[f]; !ok {
				p = append(p, "error: details.toml: "+f+" is missing")
			} else if v == "" {
				p = append(p, "error: details.toml: "+f+" is empty")
			}
		}
	} else if !errors.Is(err, errNoDetails) {
		p = append(p, "error: "+err.Error())
	}
	pdfs := cvs(w.Profile)
	if len(pdfs) == 0 {
		p = append(p, noCVs)
	}
	for _, pdf := range pdfs {
		if _, err := os.Stat(textOf(pdf)); err != nil {
			p = append(p, "error: cv/"+filepath.Base(pdf)+" has no extracted text; run bpe setup")
		}
	}
	if s, err := secrets(w.Profile); err == nil {
		for _, k := range secretKeys {
			if v, ok := s[k]; !ok {
				p = append(p, "error: secrets.env: "+k+" is missing")
			} else if v == "" {
				p = append(p, "error: secrets.env: "+k+" is empty")
			}
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		p = append(p, "error: secrets.env can't be read: "+err.Error())
	}
	return p
}
