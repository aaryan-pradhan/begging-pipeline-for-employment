# 07: Message checks

**What to build:** Before anything is queued for review, `bpe` checks the draft. It blocks flattery, filler, placeholders, claims that aren't on the chosen CV, over-long messages, and messages to firms the student must not contact on that channel. The output names each problem so the agent can fix the draft.

Port from: the old `msg_check.py` and the BANNED list in `review.py`. Do not port their sample good draft, which contains the author's facts: write a fake one.

**Blocked by:** 02 (Profile), 06 (Firm sets)

**Status:** ready-for-agent

- [ ] `bpe msg check <channel> <firm|-> <file> [CV]` prints one line per violation and exits 1, or prints `ok`.
- [ ] Length: email at most 100 words (body only, the `Subject:` line excluded); dm and inmail at most 50 words; invite at most 200 chars. Output: `N words > M for <channel>` or `N chars > 200 for invite`.
- [ ] Label lines such as `subject:`, `hook:` or `body:` are flagged as `label: X:`. Skipped for `form`, so JSON keys pass.
- [ ] Flattery and filler: a case-insensitive phrase list (em dash, "hope you", "i'd love", "just checking in", "excited", admire, impressive, big/huge fan, amazing, incredible, "love what you", and the rest of the old list). Output: `flattery: "x"`.
- [ ] Placeholders: `<…>`, `[…]` or `{…}` up to 40 chars, and TODO, TBD, XXX, lorem. Output: `placeholder: x`.
- [ ] Claims: any number containing `.`, `,` or `%` must appear literally in the chosen CV variant's extracted text, or in any variant's text if no CV is given. Plain integers are not checked. Output: `claim not in <CV>: n`.
- [ ] An email without a CV, or naming a CV variant with no PDF in the profile, is a violation.
- [ ] Firm gate (skipped for `-`): closed is always refused; campus is refused unless the channel is form or the college channel; protected is refused unless the channel is invite. Output: `firm <state>: <reason>`.
- [ ] Tests cover every rule, including: "a message with a claim not on the CV is blocked", a college-channel message to a campus firm allowed, and a reply to a closed firm flagged.

## Comments

### 2026-12-01: in progress (stopped at a usage limit)

Built on branch `07-message-checks`: `bpe msg check` with every rule tested through `run`. Review rounds 1 and 2 have run; round-1 findings are fixed.

Differences from the port source:
- "INMO" was dropped from the flattery list. It was a fact about the author, not a phrase.
- The college channel is named `campus`, matching the store's campus channel.
- With no CV named, the claim line reads `claim not in any CV: n`.
- Unknown channels and empty firm names are errors.
- "no CV file" applies to every channel, not just email.
- Claims are checked in the Subject line too.
- A claim must equal one of the CV's own whole numbers.
- Flattery matches whole words. The em dash matches anywhere.

Skipped findings:
- Dates and versions count as claims, because the ticket says "any number containing . , or %".
- The `.pdf`/case CV-name nit.

Round-2 findings still to fix (test-first):
- `-` as firm skips the gate on every channel. Allow it only for `reply`.
- An empty draft, or a Subject line alone, passes. Flag it.
- With no CV named, one variant missing its .txt fails drafts that have no claims.
- The label tail `[^:\n]{0,10}:` flags "Ask me after 5:30". Allow only markup before the colon.
- Placeholders flag `<a@example.com>` and `[text](url)`.
- `**Subject:**` is not stripped as the subject.
- Standards: add a `wantOK` test helper, precompile the flattery regexps, and bind `firm` once.

Not yet done: round 3, closing the ticket, the PR, CI and the merge.
