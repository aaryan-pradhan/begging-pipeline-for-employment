// Package store is the only code that touches the database,
// profile/bpe.db. bpe check fails on SQL anywhere else.
package store

import (
	"database/sql"
	_ "embed"
	"errors"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

// Application is one logged application. Note is empty unless the status
// carries one after a ':'. Channel is "campus" or "off"; AddApplication
// always writes "off".
type Application struct {
	ID                                                              int
	Date, Firm, Role, City, URL, CV, Status, Note, Remarks, Channel string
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

// Applications is every logged application's id, firm, role, url,
// channel, status and note.
func Applications(path string) ([]Application, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT id, firm, coalesce(role, ''), coalesce(url, ''), channel, status, coalesce(note, '') FROM applications ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Application
	for rows.Next() {
		var a Application
		if err := rows.Scan(&a.ID, &a.Firm, &a.Role, &a.URL, &a.Channel, &a.Status, &a.Note); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// SetApplication sets application id's status and note ("" for none).
func SetApplication(path string, id int, status, note string) error {
	_, err := exec(path, "UPDATE applications SET status = ?, note = ? WHERE id = ?", status, null(note), id)
	return err
}

// Init creates the database at path with its tables, or leaves it as it is.
func Init(path string) error {
	db, err := open(path)
	if err == nil {
		db.Close()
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

// Message is one polled mail. Empty strings are stored as NULL. Account
// is the address it came in on.
type Message struct {
	UID                                                                                       int
	Account, Thread, MessageID, InReplyTo, Sender, Subject, Snippet, Date, Class, Firm, Start string
}

// Mailbox is what the database remembers of one address's mailbox: its
// UIDVALIDITY ("" before the first poll) and the highest UID stored.
func Mailbox(path, address string) (validity string, lastUID int, err error) {
	db, err := open(path)
	if err != nil {
		return "", 0, err
	}
	defer db.Close()
	err = db.QueryRow("SELECT uidvalidity, last_uid FROM mailboxes WHERE account = ?", address).Scan(&validity, &lastUID)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return validity, lastUID, err
}

// AddMessages stores one batch of one address's mail and its mailbox's
// UIDVALIDITY, advancing its last UID, all or nothing. A message already
// stored is re-sorted unless it was handled. It returns the new ones.
func AddMessages(path, address, validity string, ms []Message) ([]Message, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	last, added := 0, []Message(nil)
	for _, m := range ms {
		res, err := tx.Exec(`INSERT OR IGNORE INTO messages (account, uid, thread_id, message_id, in_reply_to, sender, subject, snippet, date, class, firm, start)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, address, m.UID, null(m.Thread), null(m.MessageID), null(m.InReplyTo),
			null(m.Sender), null(m.Subject), null(m.Snippet), null(m.Date), m.Class, null(m.Firm), null(m.Start))
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			m.Account = address
			added = append(added, m)
		} else if _, err := tx.Exec("UPDATE messages SET class = ?, firm = ?, start = ? WHERE account = ? AND uid = ? AND handled = 0",
			m.Class, null(m.Firm), null(m.Start), address, m.UID); err != nil {
			return nil, err
		}
		last = max(last, m.UID)
	}
	if _, err := tx.Exec(`INSERT INTO mailboxes (account, uidvalidity, last_uid) VALUES (?, ?, ?)
		ON CONFLICT (account) DO UPDATE SET uidvalidity = excluded.uidvalidity, last_uid = max(last_uid, excluded.last_uid)`,
		address, validity, last); err != nil {
		return nil, err
	}
	return added, tx.Commit()
}

// PendingMail is the unhandled mail of the given classes, offers first,
// then oldest first.
func PendingMail(path string, classes []string) ([]Message, error) {
	return messages(path, "handled = 0 AND class IN (?"+strings.Repeat(", ?", len(classes)-1)+") ORDER BY class = 'offer' DESC, date, account, uid", anys(classes)...)
}

// Mail is the mail stored at account and uid, if any.
func Mail(path, account string, uid int) (Message, bool, error) {
	ms, err := messages(path, "account = ? AND uid = ?", account, uid)
	if err != nil || len(ms) == 0 {
		return Message{}, false, err
	}
	return ms[0], true, nil
}

// HandleMailBefore marks every unhandled mail dated before day handled,
// and says how many it marked.
func HandleMailBefore(path, day string) (int, error) {
	return exec(path, "UPDATE messages SET handled = 1 WHERE handled = 0 AND date < ?", day)
}

// Bounces is how many bounces came in on account since a UTC RFC3339 time.
func Bounces(path, account, since string) (int, error) {
	ms, err := messages(path, "class = 'bounce' AND account = ? AND date >= ?", account, since)
	return len(ms), err
}

// messages is the stored mail matching where.
func messages(path, where string, args ...any) ([]Message, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT account, uid, coalesce(thread_id, ''), coalesce(message_id, ''), coalesce(in_reply_to, ''), coalesce(sender, ''),
		coalesce(subject, ''), coalesce(snippet, ''), coalesce(date, ''), class, coalesce(firm, ''), coalesce(start, '') FROM messages WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.Account, &m.UID, &m.Thread, &m.MessageID, &m.InReplyTo, &m.Sender, &m.Subject, &m.Snippet, &m.Date, &m.Class, &m.Firm, &m.Start); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// HandleMail marks the unhandled mail at account and uid handled, and
// says how many it marked: 0 or 1.
func HandleMail(path, account string, uid int) (int, error) {
	return exec(path, "UPDATE messages SET handled = 1 WHERE handled = 0 AND account = ? AND uid = ?", account, uid)
}

// Event is one dated test or interview.
type Event struct {
	Kind, Company, Start, What string
}

// AddEvent adds e unless its company already has an event at its start.
func AddEvent(path string, e Event) error {
	_, err := exec(path, "INSERT OR IGNORE INTO events (kind, company, start, what) VALUES (?, ?, ?, ?)", e.Kind, e.Company, e.Start, null(e.What))
	return err
}

// SetMailFirm names firm on the mail at account and uid.
func SetMailFirm(path, account string, uid int, firm string) error {
	_, err := exec(path, "UPDATE messages SET firm = ? WHERE account = ? AND uid = ?", firm, account, uid)
	return err
}

// exec runs one write and returns how many rows it changed.
func exec(path, query string, args ...any) (int, error) {
	db, err := open(path)
	if err != nil {
		return 0, err
	}
	defer db.Close()
	res, err := db.Exec(query, args...)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

// Firms is every firm logged in applications, one spelling per firm
// whatever its case.
func Firms(path string) ([]string, error) {
	return textColumn(path, "SELECT min(firm) FROM applications GROUP BY firm COLLATE NOCASE")
}

// Senders is the From line of every stored mail of one class.
func Senders(path, class string) ([]string, error) {
	return textColumn(path, "SELECT DISTINCT sender FROM messages WHERE class = ?", class)
}

// textColumn runs a query that yields one text column.
func textColumn(path, query string, args ...string) ([]string, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(query, anys(args)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v sql.NullString
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v.String)
	}
	return out, rows.Err()
}

func anys(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

// Review is one draft in the review queue. Firm and CV are "" when unset.
type Review struct {
	ID                                                           int
	Channel, Firm, Person, CV, Why, Draft, Text, Status, Created string
}

// AddReview queues r as pending, its draft and text both r.Text, and
// returns its id.
func AddReview(path string, r Review) (int, error) {
	db, err := open(path)
	if err != nil {
		return 0, err
	}
	defer db.Close()
	res, err := db.Exec("INSERT INTO reviews (channel, firm, person, cv, why, draft, text, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		r.Channel, null(r.Firm), r.Person, null(r.CV), r.Why, r.Text, r.Text, r.Created)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

// null stores "" as NULL.
func null(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// Reviews is every review with one status, oldest first.
func Reviews(path, status string) ([]Review, error) {
	return reviews(path, "WHERE status = ?", status)
}

// reviews is the reviews a WHERE clause picks, oldest first.
func reviews(path, where string, args ...string) ([]Review, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT id, channel, coalesce(firm, ''), person, coalesce(cv, ''), coalesce(why, ''), draft, text, status, created_at
		FROM reviews `+where+" ORDER BY id", anys(args)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Review
	for rows.Next() {
		var r Review
		if err := rows.Scan(&r.ID, &r.Channel, &r.Firm, &r.Person, &r.CV, &r.Why, &r.Draft, &r.Text, &r.Status, &r.Created); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ReviewByID is review id, and whether there is one.
func ReviewByID(path string, id int) (Review, bool, error) {
	rs, err := reviews(path, "WHERE id = ?", strconv.Itoa(id))
	if err != nil || len(rs) == 0 {
		return Review{}, false, err
	}
	return rs[0], true, nil
}

// SetReview sets review id's status, and its text unless text is "",
// at time at.
func SetReview(path string, id int, status, text, at string) error {
	db, err := open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`UPDATE reviews SET status = ?1, text = coalesce(?2, text),
		handled_at = CASE WHEN ?1 = 'pending' THEN handled_at ELSE ?3 END WHERE id = ?4`, status, null(text), at, id)
	return err
}

// Send is one message that went out, or tried to. Result is "sent" or
// "failed: <why>".
type Send struct {
	ReviewID                        int
	Channel, Firm, Text, Result, At string
}

// LogSend closes review s.ReviewID as status (sent or failed) and keeps s,
// both or neither.
func LogSend(path, status string, s Send) error {
	db, err := open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("UPDATE reviews SET status = ?, handled_at = ? WHERE id = ?", status, s.At, s.ReviewID); err != nil {
		return err
	}
	if _, err := tx.Exec("INSERT INTO sends (review_id, channel, firm, text, result, sent_at) VALUES (?, ?, ?, ?, ?, ?)",
		s.ReviewID, s.Channel, null(s.Firm), s.Text, s.Result, s.At); err != nil {
		return err
	}
	return tx.Commit()
}

// HandledReviews is every review last handled on day (YYYY-MM-DD).
func HandledReviews(path, day string) ([]Review, error) {
	return reviews(path, "WHERE status != 'pending' AND substr(handled_at, 1, 10) = ?", day)
}

// Used is what day's sends (YYYY-MM-DD) took of each daily limit: new
// firms (first reached that day by invite, dm, inmail or email, whatever
// the case of the name), invites, dms and InMails, and emails. A failed
// send counts, as it may have gone out.
func Used(path, day string) (map[string]int, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var f, i, d, e int
	err = db.QueryRow(`SELECT
		(SELECT count(*) FROM (SELECT 1 FROM sends WHERE channel IN ('invite', 'dm', 'inmail', 'email') AND firm IS NOT NULL
			GROUP BY firm COLLATE NOCASE HAVING substr(min(sent_at), 1, 10) = ?1)),
		(SELECT count(*) FROM sends WHERE channel = 'invite' AND substr(sent_at, 1, 10) = ?1),
		(SELECT count(*) FROM sends WHERE channel IN ('dm', 'inmail') AND substr(sent_at, 1, 10) = ?1),
		(SELECT count(*) FROM sends WHERE channel = 'email' AND substr(sent_at, 1, 10) = ?1)`, day).Scan(&f, &i, &d, &e)
	return map[string]int{"firms": f, "invite": i, "dm": d, "email": e}, err
}

// Limits is every daily limit the student set.
func Limits(path string) (map[string]int, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT name, n FROM limits")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var name string
		var n int
		if err := rows.Scan(&name, &n); err != nil {
			return nil, err
		}
		out[name] = n
	}
	return out, rows.Err()
}

// SetLimit sets daily limit name to n.
func SetLimit(path, name string, n int) error {
	db, err := open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec("INSERT INTO limits (name, n) VALUES (?, ?) ON CONFLICT (name) DO UPDATE SET n = excluded.n", name, n)
	return err
}

// Sends is every send's channel, firm and time, oldest first.
func Sends(path string) ([]Send, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT channel, coalesce(firm, ''), sent_at FROM sends ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Send
	for rows.Next() {
		var s Send
		if err := rows.Scan(&s.Channel, &s.Firm, &s.At); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
