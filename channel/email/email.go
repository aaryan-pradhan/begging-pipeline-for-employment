// Package email is the email send plug-in's wire half: it builds a cold
// email or a reply, PDFs attached, and sends it over SMTPS.
package email

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"time"
)

// File is one PDF to attach, under the name the recipient sees.
type File struct {
	Name string
	PDF  []byte
}

// Message is the mail from one address to another, its body plain text
// and each of files attached. A reply names the Message-ID it answers in
// inReplyTo, which also starts its References; "" starts a thread.
func Message(from, to mail.Address, subject, inReplyTo, body string, files ...File) []byte {
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	fmt.Fprintf(&b, "From: %s\r\nTo: %s\r\nSubject: %s\r\n", from.String(), to.String(), mime.QEncoding.Encode("utf-8", subject))
	if inReplyTo != "" {
		fmt.Fprintf(&b, "In-Reply-To: %s\r\nReferences: %s\r\n", inReplyTo, inReplyTo)
	}
	fmt.Fprintf(&b, "MIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=%s\r\n\r\n", mw.Boundary())
	text, _ := mw.CreatePart(textproto.MIMEHeader{"Content-Type": {"text/plain; charset=utf-8"}, "Content-Transfer-Encoding": {"quoted-printable"}})
	qp := quotedprintable.NewWriter(text)
	qp.Write([]byte(body))
	qp.Close()
	for _, f := range files {
		att, _ := mw.CreatePart(textproto.MIMEHeader{"Content-Type": {"application/pdf"}, "Content-Transfer-Encoding": {"base64"},
			"Content-Disposition": {mime.FormatMediaType("attachment", map[string]string{"filename": f.Name})}})
		enc := base64.StdEncoding.EncodeToString(f.PDF)
		for len(enc) > 76 { // a mail line may not pass 998 characters
			fmt.Fprintf(att, "%s\r\n", enc[:76])
			enc = enc[76:]
		}
		fmt.Fprintf(att, "%s\r\n", enc)
	}
	mw.Close()
	return b.Bytes()
}

// Send logs in to the SMTPS server at addr (host:port, TLS from the first
// byte; cfg nil trusts the system's certificates) as user and sends msg
// from one address to another, once.
func Send(addr string, cfg *tls.Config, user, pass, from, to string, msg []byte) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: time.Minute}, "tcp", addr, cfg)
	if err != nil {
		return err
	}
	conn.SetDeadline(time.Now().Add(2 * time.Minute)) // a silent server fails the send instead of hanging it
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if err := c.Auth(smtp.PlainAuth("", user, pass, host)); err != nil {
		return err
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	wc, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := wc.Write(msg); err != nil {
		return err
	}
	if err := wc.Close(); err != nil {
		return err
	}
	return c.Quit()
}
