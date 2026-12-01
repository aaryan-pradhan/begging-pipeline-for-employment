// Command bpe is the pipeline's one command. Every verb runs through run,
// so tests drive it exactly as a user does, with a fake world.
package main

import (
	"database/sql"
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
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
	var msg string
	switch {
	case len(args) >= 8 && len(args) <= 9 && args[0] == "add" && args[1] == "applications":
		msg = withDB(w, func(db *sql.DB) string { return addApplication(db, w.Now(), args[2:]) })
	case len(args) == 2 && args[0] == "get":
		msg = get(w.Profile, args[1])
	case len(args) == 4 && args[0] == "answer" && args[1] == "add":
		msg = addAnswer(w.Profile, args[2], args[3])
	case len(args) >= 2 && args[0] == "answer-map":
		msg = answerMap(w.Profile, args[1:])
	case len(args) == 2 && args[0] == "answer" && args[1] != "add":
		msg = answer(w.Profile, args[1])
	case len(args) == 1 && args[0] == "setup":
		msg = setup(w)
	case len(args) == 1 && args[0] == "check":
		msg = check(w)
	default:
		fmt.Fprintln(out, usage)
		return 2
	}
	fmt.Fprintln(out, msg)
	if strings.HasPrefix(msg, "error") {
		return 1
	}
	return 0
}

//go:embed schema.sql
var schema string

// withDB opens the database inside the profile folder, creating it on first use.
func withDB(w world, f func(*sql.DB) string) string {
	if fi, err := os.Stat(w.Profile); err != nil || !fi.IsDir() {
		return "error: no profile/ folder here; run bpe from the project folder"
	}
	db, err := sql.Open("sqlite", filepath.Join(w.Profile, "bpe.db"))
	if err != nil {
		return "error: " + err.Error()
	}
	defer db.Close()
	if _, err := db.Exec(schema); err != nil {
		return "error: " + err.Error()
	}
	return f(db)
}

// addApplication logs one off-campus application:
// <firm> <role> <city> <url> <cv> <status> [remarks]. The fields, as
// printed: date | firm | role | city | url | cv | status | remarks.
func addApplication(db *sql.DB, now time.Time, args []string) string {
	f := append(append([]string{now.Format(time.DateOnly)}, args...), "")[:8] // remarks default to ""
	status, note, _ := strings.Cut(f[6], ":")
	var noteOrNull any
	if note != "" {
		noteOrNull = note
	}
	// ponytail: always channel 'off' (campus rows arrive with the college plug-in).
	_, err := db.Exec(`INSERT INTO applications (applied_at, firm, role, city, url, cv, status, note, remarks, channel)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'off')`, f[0], f[1], f[2], f[3], f[4], f[5], status, noteOrNull, f[7])
	// ponytail: matches the driver's message; firm+url is the table's only UNIQUE, so it means a repeat.
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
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
