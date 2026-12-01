# 01: Tracer: `bpe` entry point, store and CI

**What to build:** The thinnest working path through the whole system. A student runs `bpe add applications …` from the project folder. The application is recorded in a SQLite database inside `profile/`, and a second apply to the same role is refused. A contributor runs `bpe check` and CI runs the same thing on every pull request on macOS and Linux. Everything later hangs off this skeleton.

Port from: the `apply` repo's store module (`db.py`, `schema.sql`) for the `add applications` command, its dedupe rule and its status vocabulary only. Other tables arrive with the tickets that need them.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] `bpe` builds with plain `go build`, using only the standard library and `modernc.org/sqlite`.
- [ ] One entry point takes the arguments, an output stream and a world (network, mailbox, clock, profile folder). The real binary passes the real world, and tests pass a fake one.
- [ ] The profile folder is `profile/` under the project folder. Nothing assumes a home-directory location.
- [ ] The database is created inside the profile folder on first use. The `applications` table has firm, role, city, channel (campus or off), cv, status, note, url, remarks and applied_at. It is unique on firm (case-insensitive) plus url.
- [ ] `bpe add applications <firm> <role> <city> <url> <cv> <status> [remarks]` prints `added: <row>`. A repeat with the same firm (any case) and url prints `already logged: <firm> <url>` and writes nothing.
- [ ] Status must be one of `submitted`, `progress:<note>`, `offer`, `needs-you`, `skipped` or `closed:<note>`. Anything else is an `error:` line.
- [ ] Any output starting with `error` exits with code 1.
- [ ] `bpe check` runs gofmt (it fails on unformatted files), `go vet` and all tests. It prints each failure plainly and exits non-zero on any of them.
- [ ] A GitHub Actions workflow runs `bpe check` on every pull request and on pushes to main, on macOS and Linux.
- [ ] A test calls the entry point with a fake world and a fake profile. It asserts that "a second apply to the same role is refused", both on the printed output and on the database row count.
- [ ] `profile/` and `days/` are gitignored.

## Comments
