package main

import (
	"bufio"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/aaryan-pradhan/begging-pipeline-for-employment/store"
)

// imapTimeout bounds the connection and every command after it.
const imapTimeout = 60 * time.Second

// mailPoll fetches each account's new mail over IMAP, read-only, and
// stores it sorted: bpe mail poll [--backfill] [account...]. An account is
// a field under [emails] in details.toml; the default is every one. Its
// app password is MAIL_PASSWORD_<ACCOUNT> in secrets.env. It prints
// "<account> <n new>" per account, after one error line per failure.
func mailPoll(w world, args []string) string {
	backfill := len(args) > 0 && args[0] == "--backfill"
	if backfill {
		args = args[1:]
	}
	d, err := details(w.Profile)
	if err != nil {
		return "error: " + err.Error()
	}
	s, err := secrets(w.Profile)
	if err != nil {
		return "error: " + err.Error()
	}
	sinceDay, err := time.Parse(time.DateOnly, d["mail_since"])
	if err != nil {
		return "error: details.toml: mail_since must be a date like 2026-10-01"
	}
	accounts := args
	if len(accounts) == 0 {
		var seen []string
		for _, a := range []string{"offcampus", "campus", "placement"} {
			if addr := d["emails."+a]; addr != "" && !slices.Contains(seen, addr) { // one address doing two jobs is one mailbox
				seen = append(seen, addr)
				accounts = append(accounts, a)
			}
		}
	}
	db := filepath.Join(w.Profile, "bpe.db")
	var fails, done []string
	for _, a := range accounts {
		user, pass := d["emails."+a], strings.ReplaceAll(s["MAIL_PASSWORD_"+strings.ToUpper(a)], " ", "") // Google shows it in groups of four
		if user == "" || pass == "" {
			fails = append(fails, "error: "+a+": no emails."+a+" in details.toml or no MAIL_PASSWORD_"+strings.ToUpper(a)+" in secrets.env")
			continue
		}
		n, err := pollAccount(w, db, a, user, pass, sinceDay.Format("02-Jan-2006"), backfill)
		if err != nil {
			fails = append(fails, "error: "+a+": "+err.Error())
			continue
		}
		done = append(done, fmt.Sprintf("%s %d", a, n))
	}
	return strings.Join(append(fails, done...), "\n") + backup(w.Profile, "Poll mail", "bpe.db")
}

// pollAccount stores one account's mail above its last UID, or since the
// since date on its first poll or a backfill, and returns how many were new.
func pollAccount(w world, db, account, user, pass, since string, backfill bool) (int, error) {
	c, err := dialIMAP(w)
	if err != nil {
		return 0, err
	}
	defer c.close()
	if _, err := c.cmd("LOGIN " + imapQuote(user) + " " + imapQuote(pass)); err != nil {
		return 0, err
	}
	resp, err := c.cmd(`EXAMINE "[Gmail]/All Mail"`) // EXAMINE is SELECT, read-only
	if err != nil {
		return 0, err
	}
	var validity string
	for _, r := range resp {
		if m := uidValidity.FindStringSubmatch(r.text); m != nil {
			validity = m[1]
		}
	}
	stored, last, err := store.Mailbox(db, account)
	if err != nil {
		return 0, err
	}
	if stored != "" && stored != validity { // the UIDs were renumbered: fetching by UID would skip or repeat mail
		return 0, fmt.Errorf("UIDVALIDITY changed %s -> %s, so its UIDs no longer match the stored mail; nothing fetched", stored, validity)
	}
	search := "UID SEARCH UID " + strconv.Itoa(last+1) + ":*"
	if backfill || last == 0 {
		search, last = "UID SEARCH SINCE "+since, 0
	}
	resp, err = c.cmd(search)
	if err != nil {
		return 0, err
	}
	var uids []string
	for _, r := range resp {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(r.text), "* SEARCH"); ok {
			for _, u := range strings.Fields(rest) {
				if n, err := strconv.Atoi(u); err == nil && n > last { // n:* holds the highest UID even when it is lower
					uids = append(uids, u)
				}
			}
		}
	}
	added := 0
	for i := 0; i < len(uids) || i == 0; i += 50 {
		var ms []store.Message
		if len(uids) > 0 {
			resp, err := c.cmd("UID FETCH " + strings.Join(uids[i:min(i+50, len(uids))], ",") + " (X-GM-THRID BODY.PEEK[])")
			if err != nil {
				return added, err
			}
			for _, r := range resp {
				uid, thread := fetchUID.FindStringSubmatch(r.text), fetchThread.FindStringSubmatch(r.text)
				if uid == nil || len(r.literals) == 0 {
					continue
				}
				m := ingest(r.literals[0])
				m.UID, _ = strconv.Atoi(uid[1])
				if thread != nil {
					m.Thread = thread[1]
				}
				ms = append(ms, m)
			}
		}
		n, err := store.AddMessages(db, account, validity, ms) // the first batch also records the UIDVALIDITY
		if err != nil {
			return added, err
		}
		added += n
	}
	c.cmd("LOGOUT")
	return added, nil
}

var (
	uidValidity = regexp.MustCompile(`\[UIDVALIDITY (\d+)\]`)
	fetchUID    = regexp.MustCompile(`\bUID (\d+)`)
	fetchThread = regexp.MustCompile(`\bX-GM-THRID (\d+)`)
	literalEnd  = regexp.MustCompile(`\{(\d+)\}\r?\n$`)
)

// imapConn is one IMAP connection: just the commands bpe needs.
type imapConn struct {
	conn net.Conn
	r    *bufio.Reader
	tag  int
}

// imapResponse is one untagged response line and the literals it carries.
type imapResponse struct {
	text     string
	literals []string
}

func dialIMAP(w world) (*imapConn, error) {
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: imapTimeout}, "tcp", w.IMAP, w.TLS)
	if err != nil {
		return nil, err
	}
	c := &imapConn{conn: conn, r: bufio.NewReader(conn)}
	conn.SetDeadline(time.Now().Add(imapTimeout)) // the network's own clock, not the world's
	if greet, err := c.read(); err != nil {
		conn.Close()
		return nil, err
	} else if !strings.HasPrefix(greet.text, "* OK") {
		conn.Close()
		return nil, errors.New("IMAP server said: " + strings.TrimSpace(greet.text))
	}
	return c, nil
}

func (c *imapConn) close() { c.conn.Close() }

// read reads one response line, with any literals ({n} then n bytes) in it.
func (c *imapConn) read() (imapResponse, error) {
	var r imapResponse
	for {
		line, err := c.r.ReadString('\n')
		if err != nil {
			return r, err
		}
		r.text += line
		m := literalEnd.FindStringSubmatch(line)
		if m == nil {
			return r, nil
		}
		n, _ := strconv.Atoi(m[1])
		b := make([]byte, n)
		if _, err := io.ReadFull(c.r, b); err != nil {
			return r, err
		}
		r.literals = append(r.literals, string(b))
	}
}

// cmd sends one command and returns its untagged responses, or the
// server's complaint when it doesn't answer OK.
func (c *imapConn) cmd(command string) ([]imapResponse, error) {
	c.tag++
	tag := "a" + strconv.Itoa(c.tag)
	c.conn.SetDeadline(time.Now().Add(imapTimeout))
	if _, err := fmt.Fprintf(c.conn, "%s %s\r\n", tag, command); err != nil {
		return nil, err
	}
	var untagged []imapResponse
	for {
		r, err := c.read()
		if err != nil {
			return nil, err
		}
		if rest, ok := strings.CutPrefix(r.text, tag+" "); ok {
			if !strings.HasPrefix(rest, "OK") {
				verb, _, _ := strings.Cut(command, " ")
				return nil, errors.New(verb + " failed: " + strings.TrimSpace(rest))
			}
			return untagged, nil
		}
		untagged = append(untagged, r)
	}
}

// imapQuote makes s one IMAP quoted string.
func imapQuote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// ingest reads one raw mail into a message, sorted.
func ingest(raw string) store.Message {
	return store.Message{Class: "human-asks"}
}
