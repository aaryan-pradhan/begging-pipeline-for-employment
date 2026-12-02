# 09: Mail actions: auto-close, pending list, replies

**What to build:** After a poll, the tracker updates itself. A rejection closes the right application, a bounce closes the cold email, and an interview or test mail becomes a calendar event. `bpe mail pending` lists only the mail that needs the student, offers first, each with its next step. Replies go out from the account the mail came in on.

Port from: the old `close_rejected`, `close_bounced`, event creation, `pending`, `handled`, `mail`, and `smtp_send.py --reply` plus its bounce rules.

**Blocked by:** 05 (Mail polling), 08 (Review queue and email)

**Status:** done

- [x] A new `rejection` with a known firm picks the open application whose role is named in the mail, else the firm's only open application. Exactly one candidate is set to `closed:rejected <d Mon>`, and the mail is marked handled. A named role that is already closed, or two candidates, changes nothing. "not shortlisted" never counts as a rejection.
- [x] A `bounce` matches the addresses in the mail against `mailto:` applications. The first bounce at a firm sets `closed:email bounced`. The firm's second bounce sets `closed:founders on LinkedIn`.
- [x] A `progress` mail with a firm and a parsed date adds an event: INTERVIEW if "interview" is in the subject, else TEST. There is no duplicate for the same company and start.
- [x] `bpe mail pending` lists judgement classes (everything except sent, noise and ack), offers first. Each line is `id | class | firm (? if unknown) | sender | subject | thread | next step`. It prints `0` when empty. Next steps: offer means "tell the student now"; an unknown sender means "list it, log nothing"; progress with a date means `slot <start>`; a second bounce means "founders on LinkedIn"; otherwise the class default.
- [x] `bpe mail handled <id>...|--upto <date>`. `bpe mail show <id>` prints the line, the snippet and a Gmail message-id search link.
- [x] `bpe send email --reply <mail id>` needs an approved reply review. It sends from the account the mail arrived on, with the `Re:` subject, In-Reply-To and References. `A+B` attaches several CVs. No limits apply to replies.
- [x] Cold-email retry: allowed once, only when the firm's sole `mailto:` application is `closed:email bounced`, at most one send exists, and the new address differs.
- [x] Three bounces today refuse further email with a line telling the agent to stop and tell the student.
- [x] Tests feed fake mail through the fake mailbox and cover: "a rejection email closes the right application"; a named closed role and two candidates changing nothing; first and second bounce; no duplicate event from a reminder; no event without a date; the pending order and format; reply headers; the retry rule; the three-bounce stop.

## Examples

Every mail arrives through `bpe mail poll` from the fake mailbox; only mail new to the store triggers an action (a backfill refetch does nothing again). Firms are logged with `bpe add applications`. A mail id is `<emails field>:<uid>`, e.g. `offcampus:9`, falling back to the address when no field names it (Q1, decided).

### Rejection

| # | Given | Mail | Expected |
|---|---|---|---|
| R1 | Acme · SDE `submitted` | rejection from Acme, dated 10 Jan (profile zone) | SDE `closed:rejected 10 Jan`; mail handled; `mail pending` prints `0` |
| R2 | Acme · SDE `submitted`, Acme · Data Analyst `submitted` | names "Data Analyst" | Data Analyst closed; SDE unchanged |
| R3 | Acme · SDE `closed:rejected 2 Jan`, Acme · Analyst `submitted` | names "SDE" | nothing changes; mail stays pending, step `no single open application: close it by hand` |
| R4 | two open Acme applications | names neither role | nothing changes; mail stays pending |
| R5 | Acme · SDET `submitted`, Acme · SDE `progress:...` | names "SDE" | role match is whole-word, any case: SDE closes, SDET doesn't |
| R6 | Acme · SDE `submitted` | rejection with no Date header, polled on 12 Jan | `closed:rejected 12 Jan` (today) |
| R7 | Acme · SDE `submitted` | sent 10 Jan 02:00 +0530 (9 Jan in UTC) | `closed:rejected 10 Jan`: the day in the profile's zone |
| R8 | Acme · SDE `closed:...` or `skipped` only | rejection from Acme | nothing; open means submitted, progress, offer or needs-you |
| R9 | none | rejection, sender's firm unknown | nothing; pending shows `?` and `unknown sender: list it, log nothing` |
| R10 | Acme · SDE `submitted` | "You have not been shortlisted for the SDE role" (classified progress) | nothing closes |
| R11 | Acme · SDE `submitted` | "Unfortunately you have not been shortlisted for SDE" (classified rejection) | nothing closes: a mail whose subject or snippet says "not shortlisted" never auto-closes; it stays pending (Q2, decided) |

### Bounce

| # | Given | Mail | Expected |
|---|---|---|---|
| B1 | Acme `mailto:ann@acme.example.com` `submitted` | bounce whose subject or snippet names `ANN@acme.example.com` | that row `closed:email bounced`; mail stays pending, firm unset, step `retry another published address` |
| B2 | B1, then a retry Acme `mailto:bo@acme.example.com` `submitted` | bounce naming bo@ | retry row `closed:founders on LinkedIn`; the mail's firm set to Acme; step `founders on LinkedIn: /apply-referral` |
| B3 | B1 bounced as "Acme Inc"; firms.md makes "Acme Inc" an alias of Acme | second bounce for the Acme row | counts as the firm's second (firm sets decide "same firm") |
| B4 | no `submitted` mailto: row for the address | bounce naming it | nothing changes |

### Events

| # | Mail (progress, known firm) | Expected |
|---|---|---|
| E1 | subject "Acme interview", start 2026-01-15T10:00 | event `INTERVIEW · Acme · 2026-01-15T10:00 · <subject>` |
| E2 | subject "Acme online assessment", a start | event kind `TEST` |
| E3 | a reminder: same firm, same start | still one event |
| E4 | same firm, a new start (rescheduled) | a second event |
| E5 | no date found | no event; step `no date found: read it` |
| E6 | a start, sender's firm unknown | no event; step `unknown sender: list it, log nothing` |

### Pending, handled, show

| # | Input | Expected |
|---|---|---|
| P1 | no unhandled judgement mail | `0` |
| P2 | offer, rejection, progress, human-asks, linkedin, placecom, bounce, plus sent, noise, ack and a handled mail | only the seven judgement classes, offer first, then oldest first |
| P3 | an offer from Acme | `offcampus:2 \| offer \| Acme \| HR <hr@acme.example.com> \| Offer letter \| thread 1800002 \| OFFER: tell the student now` |
| P4 | firm column | the firm; `?` for rejection, progress, offer or human-asks with no firm; `-` for bounce, linkedin and placecom with no firm; `unknown sender` applies only to those four (Q3, decided) |
| P5 | next step by class | human-asks `draft a reply in its thread`; linkedin `run the LinkedIn reply flow`; placecom `run the on-campus sync`; bounce `retry another published address`; rejection `no single open application: close it by hand`; progress with a start `slot <start>`, else `no date found: read it` |
| H1 | `mail handled offcampus:3 offcampus:4 offcampus:99` (3 and 4 unhandled) | `handled 2`; they drop out of pending |
| H2 | `mail handled offcampus:3` again | `handled 0` |
| H3 | `mail handled --upto 2026-01-11` | every unhandled mail dated before 2026-01-11 handled; `handled <n>` |
| H4 | `mail show offcampus:9` | `offcampus:9 \| progress \| Acme \| <sender> \| <subject> \| <date>`, then the snippet, then `https://mail.google.com/mail/u/?authuser=asha.rao@example.com#search/rfc822msgid%3A%3C9%40mail.example.com%3E` (the port's line) |
| H5 | `mail show offcampus:99` | `error: no mail offcampus:99` |

### Reply

| # | Input | Expected |
|---|---|---|
| Y1 | approved `reply` review 3 to Ann, `bpe send email 3 --reply offcampus:9` (subject "Interview slots", Message-ID `<9@mail.example.com>`) | sent from `Asha Rao <asha.rao@example.com>` with `Subject: Re: Interview slots`, `In-Reply-To` and `References` both `<9@mail.example.com>`; review `sent`; a `reply` send logged; prints `review 3 sent in thread offcampus:9`; no application row |
| Y2 | the mail came in on the campus address | From the campus address, logged in with `MAIL_PASSWORD_CAMPUS` |
| Y3 | subject "RE: Interview slots" | subject kept as is |
| Y4 | review CV `CV_Quant+CV_Data` | two PDFs attached, `Asha_Rao_CV_Quant.pdf` and `Asha_Rao_CV_Data.pdf`; no CV: no attachment |
| Y5 | email cap and new-firm cap used up, 3 bounces today | the reply still sends |
| Y6 | `--dry-run` | prints `would send:` with From, To, Subject, In-Reply-To, Attach (if any) and the body; writes nothing |
| Y7 | review pending, or an `email` review | `error: review 3 is pending, not approved` / `error: review 3 is email, not reply` |
| Y8 | unknown mail id, or a mail with no Message-ID | `error: no stored mail <id> with a Message-ID` |
| Y9 | `bpe review add reply - ... CV_Quant+CV_Data <file>` | accepted; claims are a claim passes if any named CV has it (Q4, decided); a missing part fails `no CV file profile/cv/<part>.pdf` |

### Cold-email retry and the bounce stop

| # | Given | Send to | Expected |
|---|---|---|---|
| T1 | Acme's only mailto: row `closed:email bounced`, one email send | bo@ (new) | sends; a new `mailto:bo@...` row |
| T2 | as T1 | ann@ (the bounced address) | `error: already cold-emailed Acme: mailto:ann@acme.example.com` |
| T3 | after T1 (two mailto: rows) | carol@ | refused |
| T4 | only mailto: row still `submitted` | bo@ | refused |
| T5 | one bounced row but two email sends (a failed one counts) | bo@ | refused |
| S1 | three `bounce` mails on the offcampus address dated today (profile zone) | any cold email | `error: 3 bounces today: stop and tell the student`, with any other refusals |
| S2 | two today, one yesterday | any | sends |

### Out of scope

- A `set` verb to close an application by hand (ticket 10).
- `bpe where` and showing events (ticket 10); TEST/PPT/DEADLINE events from notices (ticket 17).
- Re-running actions on mail re-sorted by a backfill or an edited rule.
- Date and Message-ID headers on the reply (the SMTP server adds them).

## Comments

### 2026-12-02: done

Built on branch `09-mail-actions`, with every Examples row tested through `run`.

What was built:

- **Mail actions on poll.** A rejection closes the one matching open application. A bounce closes the matching cold email; a second bounce at the firm becomes "founders on LinkedIn". A dated test or interview mail becomes an event.
- **Commands.** `bpe mail pending`, `bpe mail handled` and `bpe mail show`.
- **Replies.** `bpe send email <id> --reply <mail id> [--dry-run]` sends in the mail's thread, from the account the mail came in on. It attaches any number of CVs and no limit applies to it.
- **Cold email.** It allows one retry after a bounce, and stops after three bounces in a day.
- **Mailer.** `channel/email.Message` now takes an In-Reply-To and zero or more attachments.

Differences from the port source (the ticket was followed):

- Mail ids are `<emails field>:<uid>` (Q1).
- The firm column shows `?` for firm news with no firm, and `-` for bounce, linkedin and placecom (Q3).
- The pending step shows the start that was stored when the mail was sorted, rather than re-reading the mail.
- The three-bounce stop counts mail classed `bounce` on the offcampus address since midnight in the profile's zone. The port counted mailer-daemon senders.
- The `mail show` line uses the port's format, which the ticket left open.
- A reply prints `review N sent in thread <mail id>` and logs its result as `sent`, the same as a cold email.

Decisions:

- An offer from an unknown firm shows `?`, and its step stays `OFFER: tell the student now`. The offer outranks the unknown-sender rule.
- The fake mail servers in the tests now share one trusted certificate pool, so a test can run IMAP and SMTP together.

Open questions from the review. None of these inputs is in the Examples table:

1. **`mail handled --upto <date>` uses UTC.** It compares the stored UTC date with the bare date. A mail sent at 03:00 IST on 11 Jan (21:30 UTC on 10 Jan) therefore counts as before 11 Jan. Should the day be read in the profile's zone, as R7 and S1 do?
2. **Rejections ignore firm aliases.** A rejection matches applications by exact firm name, ignoring case, whereas bounces use the firm sets (B3). Should a rejection also find an application logged under an alias?
3. **Failed actions are not retried.** If an action fails during a poll, the rest of that batch is stored but never acted on, and a later poll does not retry them because they are no longer new. Should a failed action be logged, or retried?
4. **Sends keep spaces in the password.** `mail poll` strips spaces from `MAIL_PASSWORD_*`, since Google shows it in groups of four. The cold-email send (from ticket 08) and the reply send do not. Should they strip spaces too?
5. **The step for a "not shortlisted" rejection.** Such a mail stays pending with the default step `no single open application: close it by hand`. Should it get its own step?
6. **A reply review with no address in who.** It is refused with `error: need an address in who`, and no test covers this case. Is that the wanted line?
