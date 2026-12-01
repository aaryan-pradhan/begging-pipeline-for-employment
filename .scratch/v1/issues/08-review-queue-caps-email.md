# 08: Review queue, send limits and email channel

**What to build:** Nothing goes out without the student's yes. A draft is queued, checked, shown, approved and only then sent. This ticket builds that gate end to end for the first channel, email over SMTP, plus the daily send limits. It also creates the channel plug-in point: one folder, one registration line and one fake-sample test per channel. `bpe check` fails when a registered plug-in has no test.

Port from: the old `review` commands, `caps`, `approved()` and `smtp_send.py`. Replies, bounce retries and the bounce stop come in 09, because they need the mail store.

**Blocked by:** 04 (Profile git backups), 07 (Message checks)

**Status:** done

- [x] `bpe review add <channel> <firm|-> <who> <CV|-> <why> <file>` runs the message checks. On any violation it prints the `error:` lines and queues nothing. Otherwise it prints `review N pending`.
- [x] `bpe review approve|drop <ids>`. `bpe review edit <id> <file>`: the row stays pending, the original draft is kept, and the checks run again. `bpe review sent|failed <id> [why]` requires an approved row and logs a send.
- [x] `bpe review` lists pending items as `[id] who · firm · channel · cv / why / text`, wrapped at 80 columns. `bpe review day [date]` shows draft vs final only where they differ.
- [x] An unknown review subcommand is `error: no review command X` (fails closed). Acting on a non-pending row is `error: review N is <status>`.
- [x] Review statuses: pending, approved, sent, dropped, failed.
- [x] Limits: defaults are 20 new firms, 20 invites, 40 dms (InMail counts as dm) and 15 emails a day. `bpe caps` prints them, and `bpe caps <name> <n>` overrides one. Today's usage counts sends by channel, and failed sends count. A new firm is one whose first outreach send (invite, dm, inmail, email) is today. Forms and the college channel are excluded.
- [x] `bpe send email <id> [--dry-run]` sends from the off-campus account over SMTP with TLS on port 465, using the password from secrets.
  - Requirements: an approved email review; first line `Subject:`; `who` contains an address; the CV PDF exists.
  - The CV is attached as `<First_Last>_CV.pdf`, built from the profile name. The sender display name comes from the profile.
  - `--dry-run` prints `would send:` with the headers and body.
- [x] Refusals: a firm already cold-emailed; the email limit reached; the new-firm limit reached.
- [x] On success the send is logged, an application is added (role `Cold email`, url `mailto:<addr>`, remarks `via email; review N`), and the profile backup runs. An SMTP error logs a failed send, with no retry.
- [x] A channel registration file lists every channel. `bpe check` fails with a plain line naming any registered plug-in that has no test.
- [x] Tests use a fake SMTP server in the fake world and cover: the full review lifecycle; "the daily send limit stops the next send"; failed sends counting toward limits; a second cold email to the same firm refused; the dry run; the missing-test check.

## Examples

Fake world: the example profile (Asha Rao, `asha.rao@example.com`), firms.md with Example Capital closed, CV_Quant.pdf with its text, clock at 2026-01-15, a fake SMTPS server. `good` is a clean cold email starting `Subject: Full-time quant role - Asha Rao (can start now)`; `bad` is the same with `Hi <First name>,`.

### Review queue

| # | Input | Expected |
|---|---|---|
| 1 | `review add email "Zeta Capital" "Ann Lee <ann@zeta.example.com>" CV_Quant "runs a vol fund" good` | `review 1 pending`, exit 0; row pending, draft = text |
| 2 | `review add email "Zeta Capital" "Ann Lee <ann@zeta.example.com>" CV_Quant x bad` | `error: placeholder: <First name>`, exit 1; no row |
| 3 | `review add email Zeta Ann - x good` (no CV) | `error: email without a CV`; no row |
| 4 | `review add dm "Example Capital" Bo - x dm` (closed firm) | `error: firm closed: …`; no row |
| 5 | `review add fax …`, a missing file, `-` firm on a dm | msg check's own `error:` line; no row |
| 6 | `review add` with too few or too many words | usage, exit 2 |
| 7 | `review` with nothing pending | `0` |
| 8 | `review` with 1 (email) and 2 (dm, no CV) pending | `[1] Ann Lee <ann@zeta.example.com> · Zeta Capital · email · CV_Quant` / `    why: runs a vol fund` / blank / text; then a blank line and `[2] Bo Chen · Beta · dm` (no CV, so no CV part); every text line wrapped at 80 |
| 9 | a text line holding one word longer than 80 (a URL) | the word stays whole on its own line |
| 10 | `review edit 1 bad` | `error: placeholder: <First name>`; text unchanged, still pending |
| 11 | `review edit 1 edited` | `review 1 pending (edited)`; text = edited, draft = original |
| 12 | `review approve 1` | `review 1 approved` |
| 13 | `review drop 2`, then `review approve 2 9` | `review 2 dropped`; then `error: review 2 is dropped` / `error: no review 9`, exit 1 |
| 14 | `review approve 3 4` (both pending) | `review 3 approved` / `review 4 approved` |
| 15 | `review approve x` | `error: no review x` |
| 16 | `review edit 1 edited` when 1 is approved | `error: review 1 is approved` |
| 17 | `review show 3` | `error: no review command show`, exit 1; nothing changes |
| 18 | `review sent 3` (approved dm) | `review 3 sent`; send logged: channel dm, firm, review 3, result `sent` |
| 19 | `review failed 1 bounced` (approved) | `review 1 failed`; send logged with result `failed: bounced` |
| 20 | `review sent 2` (dropped) / `review sent 4` (pending) | `error: review 2 is dropped, not approved` / `error: review 4 is pending, not approved` |
| 21 | `review day` | today's handled reviews: `[1] failed · Ann Lee <…> · Zeta Capital · email` / `    draft: <one line>` / `    final: <one line>`; an unedited one shows only `    text: <one line>` |
| 22 | `review day 2026-01-14` with none that day | `0` |
| 23 | any review write (add, approve, drop, edit, sent, failed) with profile/ a git repo | bpe.db committed |

### Limits

| # | Input | Expected |
|---|---|---|
| 24 | `caps` on a fresh store | `firms 0/20` / `invite 0/20` / `dm 0/40` / `email 0/15` |
| 25 | today: invite Acme, dm Acme, dm Beta, inmail Beta, email Old (Old had a dm in 2025), form Gamma, campus Delta | `firms 2/20` / `invite 1/20` / `dm 3/40` / `email 1/15` |
| 26 | a failed email send today | counts in `email` and, if the firm is new, in `firms` |
| 27 | `caps email 10` | the four lines with `email 1/10`; later `caps` shows 10 too |
| 28 | `caps foo 3` | `error: no limit foo; want firms, invite, dm or email` |
| 29 | `caps email abc` or `caps email -1` | `error: a limit is a whole number, 0 or more` (0 stops the channel) |
| 30 | `zeta capital` and `Zeta Capital` sends | one firm (case ignored) |

### Sending email

| # | Input | Expected |
|---|---|---|
| 31 | `send email 1 --dry-run` (approved) | `would send:` / `From: Asha Rao <asha.rao@example.com>` / `To: Ann Lee <ann@zeta.example.com>` / `Subject: Full-time quant role - Asha Rao (can start now)` / `Attach: Asha_Rao_CV.pdf (CV_Quant)` / blank / body without the Subject line; nothing sent or written |
| 32 | `send email 1` (approved) | SMTPS login as `asha.rao@example.com` with MAIL_PASSWORD_OFFCAMPUS; the server gets the mail with the PDF as `Asha_Rao_CV.pdf`; prints `added: 2026-01-15 \| Zeta Capital \| Cold email \|  \| mailto:ann@zeta.example.com \| CV_Quant \| submitted \| via email; review 1`; review sent; send logged; bpe.db backed up |
| 33 | `send email 1` (pending) | `error: review 1 is pending, not approved` |
| 34 | `send email 3` (an approved dm) | `error: review 3 is dm, not email` |
| 35 | `send email 9` | `error: no review 9` |
| 36 | first line not `Subject:`, or who with no address | `error: need a "Subject:" first line and an address in who` |
| 37 | the CV PDF deleted after approval | `error: no CV file profile/cv/CV_Quant.pdf` |
| 38 | Zeta already has a `mailto:` application, or any email send (sent or failed) | `error: already cold-emailed Zeta Capital: mailto:…` (or `: sent <time>`); aliases from firms.md count as the same firm |
| 39 | 15 email sends today | `error: email cap reached: 15/15` |
| 40 | a firm with no outreach yet, 20 new firms today | `error: new-firm cap reached: 20/20` |
| 41 | a firm already reached by a dm, 20 new firms today | not refused for the new-firm cap |
| 42 | several refusals at once | one `error:` line each; also on `--dry-run` |
| 43 | the server refuses the login or the mail | `error: send failed: <reason>`, exit 1; review failed; send logged as `failed: <reason>`; no application; no retry |
| 44 | the server can't be reached | same as 43 |
| 45 | MAIL_PASSWORD_OFFCAMPUS missing from secrets.env | `error: secrets.env has no MAIL_PASSWORD_OFFCAMPUS`; nothing logged, review stays approved |
| 46 | profile name `Asha K Rao` | `Asha_K_Rao_CV.pdf` (every word, joined by `_`) |
| 47 | `send dm 3` (a channel with no plug-in) | `error: no send for channel dm; want email` |

### Channel plug-in check

| # | Input | Expected |
|---|---|---|
| 48 | layout | the email plug-in is the folder `channel/email/` (builds the message, speaks SMTPS); `cmd/bpe/channels.go` registers it with one line `"email": sendEmail,`; its test is `cmd/bpe/channel_email_test.go` |
| 49 | `bpe check` with every registered plug-in's test present | no plug-in line |
| 50 | `bpe check` with `"fax": sendFax,` registered and no `cmd/bpe/channel_fax_test.go` | `error: channel plug-in fax has no test: add cmd/bpe/channel_fax_test.go` |

### Out of scope

- Bounce retry (one retry to another address) and the 3-bounces-a-day stop: ticket 09.
- Replies in a thread (`--reply`): ticket 09.
- The HTML review page: ticket 19.
- Refusing a duplicate review for the same firm and person.
- The old "store not imported" guard: v1 has no import.
- LinkedIn and form sends: tickets 13 and 14.

## Comments

### Done (2026-12-01)

Built `bpe review` (add, approve, drop, edit, sent, failed, day), `bpe caps`, and `bpe send email` with its wire half in `channel/email/`. Plug-ins are registered in `cmd/bpe/channels.go`, and `bpe check` fails on a plug-in that has no `cmd/bpe/channel_<name>_test.go`. The store gained the `reviews`, `sends` and `limits` tables. Every Examples row has a test through `run`, and the send tests use a fake SMTPS server.

Decisions:
- Limits live in their own `limits` table, not in meta JSON.
- A review keeps `handled_at`, so `review day` lists what was handled that day, not what was queued that day. The code review found the first version was wrong here.
- SMTP replies are printed the way the server sent them (`550 5.1.1 no such user`). Go's textproto error quotes them.

Where this differs from the port (apply's `.claude/skills/`), following the ticket:
- InMail counts toward the dm limit. The port didn't count it.
- `caps <name> <n>` refuses an unknown name and anything other than a whole number of 0 or more. The port added unknown keys and crashed on non-numbers.
- Wrapping at 80 keeps a word longer than 80 whole. The port broke it.
- Every review write runs the profile backup. The port backed up only some of them.
- The "store not imported" guard is dropped, and bounce retry and the 3-bounces stop move to ticket 09.

Open questions (from the code review: inputs the Examples table doesn't cover):
- `review approve 1 9` prints `review 1 approved` then `error: no review 9` and exits 0, because `run` fails only when the first line is an error. Should a mixed batch exit 1?
- `caps` counts new firms ignoring case only (row 30), while the send refusal treats firms.md aliases as one firm. A firm reached under an alias counts as new in `caps` but as already reached when sending. Should `caps` match aliases too?
- `review edit <id> <empty file>` keeps the old text and prints `review N pending (edited)`, unless the message checks reject an empty draft. Should an empty edit be refused?
- `review day <not-a-date>` prints `0` instead of an error.
- If an email goes out but adding its application then fails (a database error), the output starts with `error:` and the send row is not backed up. This can't be reached through `run` with the fake world. Should a sent mail always report success and back up, whatever happens to the application row?

