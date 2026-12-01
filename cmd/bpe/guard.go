package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// homePath is a path that only works on one machine: a /Users/<name>/ or
// /home/<name>/ prefix, or one built from the home directory.
var homePath = regexp.MustCompile(`/(Users|home)/[\w.-]+/|os\.UserHomeDir|\$HOME\b|\$\{HOME\}|(^|[^\w.])~/`)

// guards scans every file git tracks in the project folder dir for the
// mistakes a contributor keeps making, one error line per hit. It scans
// tracked files only, so the gitignored profile/ is never read.
func guards(dir string) []string {
	cmd := exec.Command("git", "ls-files", "-z")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil // ponytail: not a git repo (a zip download), so no contributor to guard
	}
	var fails []string
	for _, f := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		b, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			continue // tracked but deleted in the working tree
		}
		for i, line := range strings.Split(string(b), "\n") {
			if homePath.MatchString(line) {
				fails = append(fails, fmt.Sprintf("error: %s:%d: absolute home path", f, i+1))
			}
		}
	}
	return fails
}
