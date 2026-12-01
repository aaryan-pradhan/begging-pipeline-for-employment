# 04: Profile git backups

**What to build:** A student who keeps `profile/` as its own private git repository gets their data backed up with history automatically. After every `bpe` verb that writes, the change is committed and pushed. A student who doesn't use git notices nothing.

Port from: the old `commit.sh` and `export_commit`. There is no markdown export any more: the database and the plain files are the only copies.

**Blocked by:** 01 (Tracer)

**Status:** ready-for-agent

- [ ] When `profile/` is a git repository, every `bpe` verb that writes commits the files it changed in `profile/`, and only those.
- [ ] The commit subject says what happened (for example `Log application: <firm>`). It is cut to 50 characters and never carries AI attribution.
- [ ] If the profile repository has a remote, `bpe` pushes. A failed push prints one warning line, but the write still succeeds.
- [ ] When `profile/` is not a git repository, nothing is committed and nothing is printed about git.
- [ ] Tests run against a temporary git repository in the fake world. They cover: a write makes exactly one commit containing only the changed files; a long subject is cut to 50 characters; no repository means no commit and no error.

## Comments
