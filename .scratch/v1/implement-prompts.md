# Implement steps, one ticket per session

Each ticket's prompt names its file and points here. Do every step in order. The user does not review: you review, fix, merge and report.

## 1. Start

- Check every ticket under the ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named after the ticket file (without .md).
- Read .scratch/v1/spec.md and the ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

## 2. Build

- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (`run` in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run `go run ./cmd/bpe check` before each commit, and commit only when it prints ok.
- Where the ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only a human can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what is needed under ## Comments, push the branch, and stop without merging.

## 3. Review and fix

- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

## 4. Close the ticket

- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.

## 5. Ship

- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with `gh pr checks --watch`. If it fails, fix the cause, run `go run ./cmd/bpe check`, push, and wait again.
- Once CI is green, run `gh pr merge --merge --delete-branch`, then `git switch main && git pull`.

## 6. Report

- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell the user in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
