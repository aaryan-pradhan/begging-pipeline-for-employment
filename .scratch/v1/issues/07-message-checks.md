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
