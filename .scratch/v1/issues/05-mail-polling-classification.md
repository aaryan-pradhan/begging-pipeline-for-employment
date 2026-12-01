# 05: Mail polling and classification (riskiest)

**What to build:** During the day's loop, a student runs `bpe mail poll`. New mail from their accounts lands in the database, and each message is sorted into one of ten classes using rules kept in a data file. Nothing runs in the background.

Riskiest ticket: Go's standard library has no IMAP client, and the spec allows no new dependency. This ticket hand-writes the small IMAP subset needed (TLS login, read-only SELECT, UID SEARCH/FETCH, Gmail thread ids) and proves it against a scripted fake server.

Port from: the old `inbox_poll.py` and `rules.py` (`classify`, `when`). Do not port their real mail corpus: the samples are hand-written fakes.

**Blocked by:** 01 (Tracer), 02 (Profile)

**Status:** ready-for-agent

- [ ] `bpe mail poll [account...]` (default: every account in the profile) connects over IMAP with TLS and a 60 s timeout. It uses the app password from the secrets file and selects `[Gmail]/All Mail` read-only. It fetches UIDs above that account's stored last UID, in batches of 50, with Gmail thread ids, and prints `<account> <n new>`.
- [ ] The first run fetches from a since-date in the profile, not a hardcoded date. `--backfill` refetches everything since that date.
- [ ] A UIDVALIDITY change stops that account with an `error:` line and doesn't advance its last UID.
- [ ] Ingest: the body is plain text, or HTML with the tags stripped. The snippet is 300 chars and dates are stored as UTC. The `messages` table is keyed by (account, uid) and keeps thread id, message id, in-reply-to, sender, subject, snippet, date, class, firm and handled. A refetch inserts nothing new and re-classifies only unhandled rows.
- [ ] The classifier is a pure function over sender, subject and body. The body is cut to its first 1000 and last 500 chars. It returns one of `sent`, `noise`, `ack`, `bounce`, `linkedin`, `placecom`, `rejection`, `progress`, `offer` or `human-asks`, using the old rule order (own address, bounce, LinkedIn, placement sender, job alert, noise domain or OTP subject, rejection with conditional clauses stripped, offer, human `Re:`, done subject, test/assessment/interview subject, ack subject, progress phrases, ack phrases, robot/newsletter, else `human-asks`).
- [ ] Every phrase list, regex, noise domain, robot-sender pattern and placement sender lives in a mail rules data file in `profile/`. The example profile ships a working generic set. Adding a firm or phrase needs no Go change. Own addresses come from the details file.
- [ ] A mail from a firm or person already in the store is never classed `noise` (fail toward pending).
- [ ] Firm lookup: one logged firm whose name is a whole word in the sender or subject, or whose name without punctuation equals a sender-domain label. A hit contained in another hit is dropped, and two distinct firms give none. Skipped for `sent`, `bounce`, `linkedin` and `placecom`.
- [ ] Date parsing returns the first date with a time, else the first date, after stripping forwarded and quoted headers. A year-less date more than 30 days before the sent date rolls to next year. Named time zones convert to the profile's time zone.
- [ ] The IMAP client is tested against a scripted fake IMAP server on loopback: login, select, fetch since last UID, batches, UIDVALIDITY change.
- [ ] A hand-written fake corpus covers all ten classes and every rule-order edge (noise-domain word boundaries, a known sender overriding noise, a job alert from a known firm, "test automation" not counting as progress, a conditional "if you are not selected" not counting as rejection) and must classify 100%.

## Comments
