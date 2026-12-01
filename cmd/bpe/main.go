// Command bpe is the pipeline's one command. Every verb runs through run,
// so tests drive it exactly as a user does, with a fake world.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/aaryan-pradhan/begging-pipeline-for-employment/store"
)

// world is everything bpe touches outside itself. The network and the
// mailbox join it with the tickets that first need them.
type world struct {
	Profile   string // the profile folder: profile/ under the project folder
	Now       func() time.Time
	Pdftotext string // the pdftotext command that extracts CV text
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, world{Profile: "profile", Now: time.Now, Pdftotext: "pdftotext"}))
}

const usage = `usage:
  bpe add applications <firm> <role> <city> <url> <cv> <status> [remarks]
  bpe get <field>   one field from profile/details.toml, e.g. emails.offcampus
  bpe answer <topic>   the saved answer whose question best matches
  bpe answer add <question> <answer>   save an answer, replacing one to the same question
  bpe answer-map <label>...   JSON {label: answer|null}, for filling a form
  bpe setup   extract each CV's text beside its PDF in profile/cv/
  bpe check   what is missing from the setup, then the guards, gofmt, go vet and all tests`

// run executes one command and returns its exit code: 1 when the output
// starts with "error", 2 for an unknown command.
func run(args []string, out io.Writer, w world) int {
	var msg, subject string
	var changed []string // the files in profile/ a write may have changed
	switch {
	case len(args) >= 8 && len(args) <= 9 && args[0] == "add" && args[1] == "applications":
		msg = addApplication(w, args[2:])
		subject, changed = "Log application: "+args[2], []string{"bpe.db"}
	case len(args) == 2 && args[0] == "get":
		msg = get(w.Profile, args[1])
	case len(args) == 4 && args[0] == "answer" && args[1] == "add":
		msg = addAnswer(w.Profile, args[2], args[3])
		subject, changed = "Save answer: "+args[2], []string{"answers.md"}
	case len(args) >= 2 && args[0] == "answer-map":
		msg = answerMap(w.Profile, args[1:])
	case len(args) == 2 && args[0] == "answer" && args[1] != "add":
		msg = answer(w.Profile, args[1])
	case len(args) == 1 && args[0] == "setup":
		msg = setup(w)
		subject = "Extract CV text"
		for _, pdf := range cvs(w.Profile) {
			rel, _ := filepath.Rel(w.Profile, textOf(pdf))
			changed = append(changed, rel)
		}
	case len(args) == 1 && args[0] == "check":
		msg = check(w)
	default:
		fmt.Fprintln(out, usage)
		return 2
	}
	fmt.Fprintln(out, msg)
	if warning := backup(w.Profile, subject, changed); warning != "" {
		fmt.Fprintln(out, warning)
	}
	if strings.HasPrefix(msg, "error") {
		return 1
	}
	return 0
}

// addApplication logs one off-campus application:
// <firm> <role> <city> <url> <cv> <status> [remarks]. The fields, as
// printed: date | firm | role | city | url | cv | status | remarks.
func addApplication(w world, args []string) string {
	if fi, err := os.Stat(w.Profile); err != nil || !fi.IsDir() {
		return "error: no profile/ folder here; run bpe from the project folder"
	}
	f := append(append([]string{w.Now().Format(time.DateOnly)}, args...), "")[:8] // remarks default to ""
	status, note, _ := strings.Cut(f[6], ":")
	err := store.AddApplication(filepath.Join(w.Profile, "bpe.db"), store.Application{
		Date: f[0], Firm: f[1], Role: f[2], City: f[3], URL: f[4], CV: f[5], Status: status, Note: note, Remarks: f[7]})
	if errors.Is(err, store.ErrLogged) {
		return "already logged: " + f[1] + " " + f[4]
	}
	if err != nil {
		return "error: " + err.Error()
	}
	return "added: " + strings.Join(f, " | ")
}

// check checks the student's setup, then runs the contributor checks in
// the project folder: the guards, gofmt, go vet and all tests. It prints one error
// line per failure, or "ok".
func check(w world) string {
	dir, fails := filepath.Dir(w.Profile), setupProblems(w)
	fails = append(fails, guards(dir)...)
	sh := func(name string, args ...string) (string, bool) {
		cmd := exec.Command(name, args...)
		cmd.Dir = dir
		b, err := cmd.CombinedOutput()
		return strings.TrimSpace(string(b)), err == nil
	}
	if out, ok := sh("gofmt", "-l", "."); !ok {
		fails = append(fails, "error: gofmt: "+out)
	} else if out != "" {
		for _, f := range strings.Split(out, "\n") {
			fails = append(fails, "error: gofmt: "+f+" needs formatting")
		}
	}
	if out, ok := sh("go", "vet", "./..."); !ok {
		fails = append(fails, "error: go vet:\n"+out)
	}
	if out, ok := sh("go", "test", "./..."); !ok {
		fails = append(fails, "error: go test:\n"+out)
	}
	if fails == nil {
		return "ok"
	}
	return strings.Join(fails, "\n")
}

// backup commits the given files in profile/ when profile/ is its own git
// repository and they changed, then pushes when it has a remote, so the
// student's data keeps a history. It returns a warning line when git
// fails, and the write itself still stands.
func backup(profile, subject string, files []string) string {
	if _, err := os.Stat(filepath.Join(profile, ".git")); err != nil || len(files) == 0 {
		return ""
	}
	git := func(args ...string) ([]byte, error) {
		cmd := exec.Command("git", append([]string{"-C", profile}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0") // a push never waits on a password prompt
		return cmd.Output()
	}
	why := func(err error) string { // git's first line of complaint
		var e *exec.ExitError
		if errors.As(err, &e) {
			if line, _, _ := strings.Cut(strings.TrimSpace(string(e.Stderr)), "\n"); line != "" {
				return line
			}
		}
		return err.Error()
	}
	for _, f := range files {
		git("add", "-A", "--", f) // fails only for a file that is neither on disk nor tracked: nothing to commit
	}
	staged, err := git(append([]string{"diff", "--cached", "--name-only", "-z", "--"}, files...)...)
	if err != nil || len(staged) == 0 {
		return ""
	}
	subject = strings.Join(strings.Fields(subject), " ") // one line, even from a multi-line answer
	if r := []rune(subject); len(r) > 50 {
		// ponytail: a long firm or question loses its tail; shorten the name instead if that hides too much.
		subject = strings.TrimSpace(string(r[:50]))
	}
	if _, err := git(append([]string{"commit", "-q", "-m", subject, "--"}, strings.Split(strings.TrimSuffix(string(staged), "\x00"), "\x00")...)...); err != nil {
		return "warning: profile/ not backed up: git commit: " + why(err)
	}
	if remotes, _ := git("remote"); len(remotes) == 0 {
		return ""
	}
	if _, err := git("push", "-q"); err != nil {
		return "warning: profile/ committed but not pushed: " + why(err)
	}
	return ""
}
