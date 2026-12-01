# Implement prompt

For each ticket, type `/clear` and paste the block below. It is the same block every time: it picks the next ready ticket, builds it, merges it once CI passes and tells you what to check afterwards.

```
/mattpocock-skills:implement the next ready ticket in .scratch/v1/issues/

Pick the ticket:
- git switch main && git pull.
- The next ready ticket is the lowest-numbered one with Status: ready-for-agent whose "Blocked by" tickets all have Status: done. Say its title. If none is ready, say which tickets are blocked and on what, then stop.
- Create a branch named after the ticket file (without .md).
- Read .scratch/v1/spec.md and the ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

While coding:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples (no real personal data).
- Commit after each small green step. Run `go run ./cmd/bpe check` before each commit.
- Where the ticket and the port source disagree, follow the ticket and record the difference under ## Comments.

When done:
- Tick each acceptance criterion that is met as written. Leave any you met only partly unticked, and say why under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Run /code-review against main and fix what it finds.
- Push and open a PR to main. Wait for CI with `gh pr checks --watch`. If it fails, fix it and push again.
- Once CI is green, merge with `gh pr merge --merge --delete-branch`, then git switch main && git pull.
- Then stop and tell me: what landed, the decisions worth a second look, and the next ready ticket.
```

To build every remaining ticket in one run instead (parallel subagents on one integration branch, much costlier), use `/implement-spec`.
