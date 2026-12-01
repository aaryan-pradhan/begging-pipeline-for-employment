# Implement guide

## How to use this

1. Type `/clear`.
2. Copy the next unticked block below and paste it into Claude Code.
3. Wait for the report. The session builds the ticket, reviews and fixes its own code, merges the PR once CI is green, ticks its box here and runs ask-matt to say what comes next. You review nothing.
4. Go to the next unticked block.

If a session reports `ready-for-human`, do what it asks (an account or a credential, for example), then paste the same block again.

Number order is safe: every ticket's blockers have lower numbers.

## Prompts

- [x] 01-tracer-bpe-store-ci (merged in PR #1)

- [x] 02-profile-lookups-setup-diagnostics

```
/mattpocock-skills:implement .scratch/v1/issues/02-profile-lookups-setup-diagnostics.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 02-profile-lookups-setup-diagnostics. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [x] 03-guard-checks

```
/mattpocock-skills:implement .scratch/v1/issues/03-guard-checks.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 03-guard-checks. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 04-profile-git-backups

```
/mattpocock-skills:implement .scratch/v1/issues/04-profile-git-backups.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 04-profile-git-backups. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 05-mail-polling-classification

```
/mattpocock-skills:implement .scratch/v1/issues/05-mail-polling-classification.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 05-mail-polling-classification. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 06-firm-sets

```
/mattpocock-skills:implement .scratch/v1/issues/06-firm-sets.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 06-firm-sets. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 07-message-checks

```
/mattpocock-skills:implement .scratch/v1/issues/07-message-checks.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 07-message-checks. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 08-review-queue-caps-email

```
/mattpocock-skills:implement .scratch/v1/issues/08-review-queue-caps-email.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 08-review-queue-caps-email. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 09-mail-actions

```
/mattpocock-skills:implement .scratch/v1/issues/09-mail-actions.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 09-mail-actions. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 10-people-follow-ups

```
/mattpocock-skills:implement .scratch/v1/issues/10-people-follow-ups.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 10-people-follow-ups. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 11-board-plugin-greenhouse

```
/mattpocock-skills:implement .scratch/v1/issues/11-board-plugin-greenhouse.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 11-board-plugin-greenhouse. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 12-lever-ashby-careers-probe

```
/mattpocock-skills:implement .scratch/v1/issues/12-lever-ashby-careers-probe.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 12-lever-ashby-careers-probe. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 13-linkedin-channels

```
/mattpocock-skills:implement .scratch/v1/issues/13-linkedin-channels.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 13-linkedin-channels. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 14-form-channel

```
/mattpocock-skills:implement .scratch/v1/issues/14-form-channel.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 14-form-channel. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 15-lessons

```
/mattpocock-skills:implement .scratch/v1/issues/15-lessons.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 15-lessons. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 16-iitkgp-college-plugin-sync

```
/mattpocock-skills:implement .scratch/v1/issues/16-iitkgp-college-plugin-sync.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 16-iitkgp-college-plugin-sync. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 17-iitkgp-notices

```
/mattpocock-skills:implement .scratch/v1/issues/17-iitkgp-notices.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 17-iitkgp-notices. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 18-iitkgp-oncampus-apply

```
/mattpocock-skills:implement .scratch/v1/issues/18-iitkgp-oncampus-apply.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 18-iitkgp-oncampus-apply. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 19-cover-letters-review-page

```
/mattpocock-skills:implement .scratch/v1/issues/19-cover-letters-review-page.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 19-cover-letters-review-page. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 20-port-the-skills

```
/mattpocock-skills:implement .scratch/v1/issues/20-port-the-skills.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 20-port-the-skills. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 21-release-binaries

```
/mattpocock-skills:implement .scratch/v1/issues/21-release-binaries.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 21-release-binaries. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 22-docs

```
/mattpocock-skills:implement .scratch/v1/issues/22-docs.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 22-docs. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```

- [ ] 23-done-gate

```
/mattpocock-skills:implement .scratch/v1/issues/23-done-gate.md

I don't review: you review, fix, merge and report. Do every step in order.

Start:
- Check every ticket on this ticket's "Blocked by" line has Status: done. If one doesn't, say which and stop.
- git switch main && git pull, then create a branch named 23-done-gate. If it exists from an earlier run, switch to it and merge main into it.
- Read .scratch/v1/spec.md and this ticket. The port source is the apply repo's .claude/skills/ only, never timetable.

Build:
- Build with /tdd, one acceptance criterion at a time. Tests go only through bpe's entry point (run in cmd/bpe) with a fake world and hand-written fake samples: made-up people at example domains, no real personal data.
- Commit after each small green step. Run go run ./cmd/bpe check before each commit, and commit only when it prints ok.
- Where this ticket and the port source disagree, follow the ticket and record the difference under ## Comments.
- If a criterion needs something only I can do (an account, a credential, a real inbox), don't fake it. Set Status: ready-for-human, say exactly what you need under ## Comments, push the branch, and stop without merging.

Review and fix:
- Run /mattpocock-skills:code-review against main (Standards and Spec), then /code-review high against main (correctness bugs).
- Fix every real finding. Fix a bug test-first: a failing test through the entry point, then the fix. Skip a finding only if it is wrong or out of scope, and note why under ## Comments.
- Repeat the reviews until no real findings remain, up to three rounds.

Close the ticket:
- Tick each acceptance criterion met as written. Leave any met only partly unticked, with the reason under ## Comments.
- Set Status: done and add a short note under ## Comments: what was built and any decision made.
- Tick this ticket's box under "Prompts" in .scratch/v1/implement-prompts.md.

Ship:
- Push, then open a PR to main, using /mattpocock-skills:pr for the body.
- Wait for CI with gh pr checks --watch. If it fails, fix the cause, run go run ./cmd/bpe check, push, and wait again.
- Once CI is green, run gh pr merge --merge --delete-branch, then git switch main && git pull.

Report:
- Run /mattpocock-skills:ask-matt to confirm the next step in the flow.
- Then tell me in a few lines: what landed, what the reviews found and fixed, any decision worth knowing, and the next ticket.
```
