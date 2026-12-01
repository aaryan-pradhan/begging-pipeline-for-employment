# 03: Guard checks: home paths, personal data, SQL boundary

**What to build:** `bpe check` stops a contributor from committing the three mistakes the author kept correcting by hand: absolute home paths, real personal contact data, and SQL scattered outside the store. Each failure names the file and line, so the fix is obvious.

Port from: the old `check_all.sh` (its AST guard that keeps SQL in the store, and its sample-address grep with an allowlist).

**Blocked by:** 01 (Tracer)

**Status:** ready-for-agent

- [ ] `bpe check` fails on an absolute home path in any tracked file (for example a `/Users/<name>/` or `/home/<name>/` prefix, or a path built from the home directory). Output is `file:line: absolute home path`.
- [ ] `bpe check` fails on an email address in any tracked file outside the example profile and outside an allowlist of fake domains (`example.com`, `example.org`, `example.net`, `.test`, `.invalid`). Output is `file:line: real email address`.
- [ ] `bpe check` fails on a phone-number pattern outside the example profile. Output is `file:line: phone number`.
- [ ] Only the store package may import the SQL driver or run SQL. Any other package that does fails `bpe check` with `file:line: SQL outside the store`.
- [ ] The allowlist lives in one place and is easy to extend.
- [ ] A test runs the check against a small fake source tree that has one of each violation and one clean file. It asserts that every violation is reported and that the clean file isn't.
- [ ] The repository itself passes all these checks.

## Comments
