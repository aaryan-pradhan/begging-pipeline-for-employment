// Package store is the only code that touches the database,
// profile/bpe.db. bpe check fails on SQL anywhere else.
package store

import (
	"database/sql"
	_ "embed"
	"errors"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

// Application is one logged application. Note is empty unless the status
// carries one after a ':'.
type Application struct {
	Date, Firm, Role, City, URL, CV, Status, Note, Remarks string
}

// ErrLogged means an application to the same firm and url is already logged.
var ErrLogged = errors.New("already logged")

// AddApplication logs one off-campus application in the database at path.
func AddApplication(path string, a Application) error {
	db, err := open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	var note any
	if a.Note != "" {
		note = a.Note
	}
	// ponytail: always channel 'off' (campus rows arrive with the college plug-in).
	_, err = db.Exec(`INSERT INTO applications (applied_at, firm, role, city, url, cv, status, note, remarks, channel)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'off')`, a.Date, a.Firm, a.Role, a.City, a.URL, a.CV, a.Status, note, a.Remarks)
	// ponytail: matches the driver's message; firm+url is the table's only UNIQUE, so it means a repeat.
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return ErrLogged
	}
	return err
}

// open opens the database at path, creating its tables on first use.
func open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
