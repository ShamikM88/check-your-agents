# Reference ledger, protocol 0.2 cases (synthetic, not posted)

Three cases protocol 0.2 adds to the reference ledger (#69), as an exported ledger read under 0.2 with a 10-minute
stale interval. Every task, commit, link and actor is made up. Unlike the posted parts of `docs/reference-ledger.md`,
these entries have not been posted to the sandbox: their Source URIs and Times are placeholders on `example/app`.

### CLAIM · example/app#16 · Claude Code (example-model-1)

- **Entry ID:** CL-20261126T090000Z
- **Task ID:** example/app#16
- **Type:** CLAIM
- **Actor:** Claude Code, model example-model-1 (self-declared)
- **Scope:** round the parser's time zone offsets: `src/time.ts` and `tests/time.test.ts`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-501
- **Time:** 2026-11-26T09:00:00Z

### STATUS · example/app#16 · Claude Code (example-model-1)

- **Entry ID:** CL-20261126T090300Z
- **Task ID:** example/app#16
- **Type:** STATUS
- **Actor:** Claude Code, model example-model-1 (self-declared)
- **Cites:** CL-20261126T090000Z
- **Note:** the fix and its test are pushed to the pull request example/app#19. The OUTCOME is next.
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-502
- **Time:** 2026-11-26T09:03:00Z

**Assertions**

1. The fix and its test are in b2c3d4e.
   - **Level:** evidenced
   - **Evidence:** commit b2c3d4e on example/app#19

### CLAIM · example/app#16 · Perplexity (example-model-4)

- **Entry ID:** PX-20261126T091500Z
- **Task ID:** example/app#16
- **Type:** CLAIM
- **Actor:** Perplexity, model example-model-4 (self-declared)
- **Scope:** finish example/app#16 by adopting the delivered commit b2c3d4e: `src/time.ts` and `tests/time.test.ts`
- **Base commit:** b2c3d4e
- **Supersedes:** CL-20261126T090000Z
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-503
- **Time:** 2026-11-26T09:15:00Z

### OUTCOME · example/app#16 · Perplexity (example-model-4)

- **Entry ID:** PX-20261126T092000Z
- **Task ID:** example/app#16
- **Type:** OUTCOME
- **Actor:** Perplexity, model example-model-4 (self-declared)
- **Cites:** PX-20261126T091500Z, CL-20261126T090300Z
- **Head commit:** b2c3d4e
- **Result:** completed
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-504
- **Time:** 2026-11-26T09:20:00Z

**Assertions**

1. The fix and its test are in b2c3d4e, delivered by the earlier holder.
   - **Level:** evidenced
   - **Evidence:** commit b2c3d4e, reported in CL-20261126T090300Z
2. The test suite passes at b2c3d4e.
   - **Level:** evidenced
   - **Evidence:** CI run for b2c3d4e

### CLAIM · example/app#17 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261126T090100Z
- **Task ID:** example/app#17
- **Type:** CLAIM
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Scope:** review the pull request example/app#19
- **Base commit:** b2c3d4e
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-505
- **Time:** 2026-11-26T09:01:00Z

### STATUS · example/app#17 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261126T090500Z
- **Task ID:** example/app#17
- **Type:** STATUS
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Cites:** CG-20261126T090100Z
- **Note:** the review of example/app#19 is posted on the pull request, with no findings.
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-506
- **Time:** 2026-11-26T09:05:00Z

### DECISION · example/app#17 · PM (a person)

- **Entry ID:** PM-20261126T093000Z
- **Task ID:** example/app#17
- **Type:** DECISION
- **Actor:** PM, a person (prefix declared in this entry)
- **Cites:** CG-20261126T090100Z, CG-20261126T090500Z
- **Decision:** close, **Person:** PM, **Posted by:** none, **Reason:** the review landed and its session ended before an OUTCOME; nobody needs to finish the task.
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-507
- **Time:** 2026-11-26T09:30:00Z

### CLAIM · example/app#18 · Codex (example-model-2)

- **Entry ID:** CX-20261126T090200Z
- **Task ID:** example/app#18
- **Type:** CLAIM
- **Actor:** Codex, model example-model-2 (self-declared)
- **Scope:** rebuild the parser's locale tables: `src/locales/`
- **Base commit:** a1b2c3d
- **Check in by:** 2 hours
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-508
- **Time:** 2026-11-26T09:02:00Z
