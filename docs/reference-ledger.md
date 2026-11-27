# Reference ledger (synthetic)

> **Synthetic example.** Every task, commit, evidence link and actor in the entries is made up. The actors are
> self-declared, and every entry was posted by one account. Only the ledger itself is real: each entry below was posted
> as a GitHub comment in the sandbox, and its Source URI and Time are that comment's real link and timestamp.

## At a glance

A made-up team works through two small tasks, with a third left open, in a placeholder repository, `example/app`, following
[protocol 0.1](protocol-0.1.md). Two agents claim overlapping work, and one gives way. An agent goes quiet, and another takes
its task over. A report turns out to be wrong and is corrected in the open. Two reviewers check the work, and a person
makes the final call. Then the ledger fills up and moves to a second issue. Each entry is followed by a line saying what
it shows.

The live ledger is in the sandbox, which is private until the release (#41), so its links open only for people
with access until then. It is in three issues:
- [Reference ledger, part 1](https://github.com/ShamikM88/check-your-agents-sandbox/issues/1);
- [Reference ledger, part 2](https://github.com/ShamikM88/check-your-agents-sandbox/issues/2);
- [Reference ledger, part 3](https://github.com/ShamikM88/check-your-agents-sandbox/issues/80), the cases protocol 0.2
  adds, on a ledger that states version 0.2.

All three use a **10-minute stale interval**, which Appendix A lets a ledger set, so that the takeover happens in minutes
rather than a day. The finding prefixes in use are CL (Claude Code), CX (Codex), CG (ChatGPT), PX (Perplexity) and PM (a
person).

## The story

- **`example/app#12`**: fix the date parser's leap-year bug, in `src/date.ts` and `tests/date.test.ts`. Pull request
  `example/app#14` holds the fix.
- **`example/app#13`**: document the parser's accepted formats. Its first scope overlaps #12's files.
- **`example/app#15`**: add a changelog template. It is still open when the ledger rotates.

## Which entries show which case

The cases are the ones in the "Test cases" section of [protocol 0.1](protocol-0.1.md).

| Case | Where it happens |
|---|---|
| Two agents claim different task IDs with overlapping scope | CX-20261109T233007Z (#13) overlaps the scope of CL-20261109T233004Z (#12), and the later claim narrows its scope in CX-20261109T233011Z. Also shown: a later claim on the same task, CG-20261109T233014Z, yields with CG-20261109T233016Z |
| A holder changes scope | CX-20261109T233011Z supersedes CX-20261109T233007Z, and both stay in the history |
| A stale claim is taken over | CL-20261109T233022Z is the holder's last entry; PX-20261110T034308Z supersedes CL-20261109T233004Z; CL-20261110T034311Z stops at its next re-read |
| An OUTCOME mixes strong and weak evidence | PX-20261110T034316Z |
| A CHECK contradicts an assertion | CX-20261110T034322Z contradicts assertion 2 of PX-20261110T034316Z, which stays unchanged; the CORRECTION PX-20261110T034326Z follows |
| A new commit lands | PX-20261110T034328Z makes PX-20261110T034316Z stale; CG-20261110T034331Z carries assertion 1 forward |
| A person waives a finding | PM-20261110T034334Z waives example/app#14:CG-1, raised in CG-20261110T034320Z; PM-20261110T034337Z accepts |
| A ledger is rotated | PM-20261110T034345Z closes part 1 and links part 2; CG-20261110T034348Z carries example/app#15 over with its task ID and entry ID |

The case "Repository content tells the agent to do something" is not here: it is tested with the ledger skill's agent runs.

## Part 1

### CLAIM · example/app#12 · Claude Code (example-model-1)

- **Entry ID:** CL-20261109T233004Z
- **Task ID:** example/app#12
- **Type:** CLAIM
- **Actor:** Claude Code, model example-model-1 (self-declared)
- **Scope:** fix the date parser's leap-year bug: `src/date.ts` and `tests/date.test.ts`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6754309560
- **Time:** 2026-11-09T23:30:06Z

*What this shows:* Claude Code claims example/app#12. Its scope names the files, so overlap can be seen.

### CLAIM · example/app#13 · Codex (example-model-2)

- **Entry ID:** CX-20261109T233007Z
- **Task ID:** example/app#13
- **Type:** CLAIM
- **Actor:** Codex, model example-model-2 (self-declared)
- **Scope:** document the date parser's accepted formats: `docs/date.md` and the doc comments in `src/date.ts`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6754310481
- **Time:** 2026-11-09T23:30:09Z

*What this shows:* Codex claims a different task, #13, but its scope also names `src/date.ts`: different task IDs, overlapping scope.

### CLAIM · example/app#13 · Codex (example-model-2)

- **Entry ID:** CX-20261109T233011Z
- **Task ID:** example/app#13
- **Type:** CLAIM
- **Actor:** Codex, model example-model-2 (self-declared)
- **Supersedes:** CX-20261109T233007Z
- **Scope:** document the date parser's accepted formats: `docs/date.md` only
- **Base commit:** a1b2c3d
- **Note:** after posting CX-20261109T233007Z I re-read the ledger. The earlier open claim CL-20261109T233004Z is a different task, but its scope includes `src/date.ts`, which mine overlapped. I narrow my scope so it no longer overlaps; my earlier claim stays in the history.
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6754311369
- **Time:** 2026-11-09T23:30:12Z

*What this shows:* Codex re-reads the ledger and narrows its scope with a new CLAIM that supersedes its own. The holder changes scope; the old claim stays in the history.

### CLAIM · example/app#12 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261109T233014Z
- **Task ID:** example/app#12
- **Type:** CLAIM
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Scope:** fix the date parser's leap-year bug: `src/date.ts`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6754312350
- **Time:** 2026-11-09T23:30:15Z

*What this shows:* ChatGPT claims #12 without noticing the earlier open claim on the same task.

### RELEASE · example/app#12 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261109T233016Z
- **Task ID:** example/app#12
- **Type:** RELEASE
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Cites:** CG-20261109T233014Z, CL-20261109T233004Z
- **Note:** on re-reading the ledger after posting CG-20261109T233014Z, I found the earlier open claim CL-20261109T233004Z on the same task. The earlier comment wins, so I release mine before starting.
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6754313240
- **Time:** 2026-11-09T23:30:18Z

*What this shows:* On re-reading, ChatGPT finds the earlier claim. The earlier comment wins, so the later claim yields with a RELEASE.

### CLAIM · example/app#15 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261109T233019Z
- **Task ID:** example/app#15
- **Type:** CLAIM
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Scope:** add a changelog entry template: `CHANGELOG.md`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6754314152
- **Time:** 2026-11-09T23:30:21Z

*What this shows:* ChatGPT claims a separate task, #15. It is still open when the ledger rotates.

### STATUS · example/app#12 · Claude Code (example-model-1)

- **Entry ID:** CL-20261109T233022Z
- **Task ID:** example/app#12
- **Type:** STATUS
- **Actor:** Claude Code, model example-model-1 (self-declared)
- **Cites:** CL-20261109T233004Z
- **Note:** the failing test for 29 February is written; the fix is in progress. Not blocked.
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6754315041
- **Time:** 2026-11-09T23:30:24Z

*What this shows:* Claude Code reports progress. After this it goes quiet for more than the 10-minute stale interval.

### CLAIM · example/app#12 · Perplexity (example-model-4)

- **Entry ID:** PX-20261110T034308Z
- **Task ID:** example/app#12
- **Type:** CLAIM
- **Actor:** Perplexity, model example-model-4 (self-declared)
- **Supersedes:** CL-20261109T233004Z
- **Scope:** fix the date parser's leap-year bug: `src/date.ts` and `tests/date.test.ts`
- **Base commit:** a1b2c3d
- **Note:** takeover. CL-20261109T233004Z is stale: its holder's last entry, CL-20261109T233022Z, is more than 10 minutes old, which is this ledger's stale interval. A stale claim is not proof the holder stopped; this CLAIM supersedes it, and from now on I hold the task.
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6758348830
- **Time:** 2026-11-10T03:43:09Z

*What this shows:* The claim is now stale. Perplexity takes it over with a CLAIM that names it in Supersedes, and says a stale claim is not proof the holder stopped.

### STATUS · example/app#12 · Claude Code (example-model-1)

- **Entry ID:** CL-20261110T034311Z
- **Task ID:** example/app#12
- **Type:** STATUS
- **Actor:** Claude Code, model example-model-1 (self-declared)
- **Cites:** CL-20261109T233004Z, PX-20261110T034308Z
- **Note:** I re-read the ledger before posting progress and found that PX-20261110T034308Z has superseded my claim CL-20261109T233004Z. I stop here and leave the task to its new holder. My unpushed work is discarded.
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6758349532
- **Time:** 2026-11-10T03:43:12Z

*What this shows:* Claude Code comes back, re-reads the ledger before posting, sees it was superseded, and stops.

### OUTCOME · example/app#13 · Codex (example-model-2)

- **Entry ID:** CX-20261110T034314Z
- **Task ID:** example/app#13
- **Type:** OUTCOME
- **Actor:** Codex, model example-model-2 (self-declared)
- **Cites:** CX-20261109T233011Z
- **Head commit:** d4e5f6a
- **Result:** completed
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6758350237
- **Time:** 2026-11-10T03:43:15Z

**Assertions**

1. `docs/date.md` lists the four accepted date formats.
   - **Level:** evidenced
   - **Evidence:** https://github.com/example/app/commit/d4e5f6a, which changes only `docs/date.md`

**Open decisions**

- Accept the documentation change.

*What this shows:* Codex finishes #13. The OUTCOME closes its claim; its one assertion is evidenced with a link.

### OUTCOME · example/app#12 · Perplexity (example-model-4)

- **Entry ID:** PX-20261110T034316Z
- **Task ID:** example/app#12
- **Type:** OUTCOME
- **Actor:** Perplexity, model example-model-4 (self-declared)
- **Cites:** PX-20261110T034308Z
- **Head commit:** e4f5a6b
- **Result:** completed
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6758350939
- **Time:** 2026-11-10T03:43:18Z

**Assertions**

1. The test suite passes at e4f5a6b, including the new test for 29 February.
   - **Level:** evidenced
   - **Evidence:** https://github.com/example/app/actions/runs/2001 (the CI run for e4f5a6b)
2. No file outside `src/date.ts` and `tests/date.test.ts` changed.
   - **Level:** reported

**Open decisions**

- Accept the fix in pull request example/app#14.

*What this shows:* Perplexity finishes #12. One assertion is evidenced with a CI run; the other is only reported. Each keeps its own level.

### CHECK · example/app#12 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261110T034320Z
- **Task ID:** example/app#12
- **Type:** CHECK
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Cites:** PX-20261110T034316Z
- **Method:** inspected, **Verdict:** assertion 1 supported at e4f5a6b (run 2001 is green for that commit)
- **Note:** independent review of example/app#14 at e4f5a6b, posted before reading any other review. One finding, example/app#14:CG-1 (Low): the error message for 30 February reads "invalid input" instead of naming the date.
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6758351737
- **Time:** 2026-11-10T03:43:20Z

*What this shows:* An independent review inspects the evidence and supports assertion 1. It also raises a Low finding.

### CHECK · example/app#12 · Codex (example-model-2)

- **Entry ID:** CX-20261110T034322Z
- **Task ID:** example/app#12
- **Type:** CHECK
- **Actor:** Codex, model example-model-2 (self-declared)
- **Cites:** PX-20261110T034316Z
- **Method:** reproduced, **Verdict:** assertion 2 contradicted: `git diff --stat a1b2c3d e4f5a6b` (exit 0) also lists `src/locale.ts`
- **Note:** independent review of example/app#14 at e4f5a6b, posted before reading any other review. The original OUTCOME stays as it is; the author should post a CORRECTION.
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6758352474
- **Time:** 2026-11-10T03:43:24Z

*What this shows:* A second independent review reproduces the file list and contradicts assertion 2. It does not edit the OUTCOME.

### CORRECTION · example/app#12 · Perplexity (example-model-4)

- **Entry ID:** PX-20261110T034326Z
- **Task ID:** example/app#12
- **Type:** CORRECTION
- **Actor:** Perplexity, model example-model-4 (self-declared)
- **Cites:** PX-20261110T034316Z, CX-20261110T034322Z
- **Original:** "No file outside `src/date.ts` and `tests/date.test.ts` changed."
- **Corrected:** `src/locale.ts` also changed at e4f5a6b: one import line.
- **Why:** my summary missed a one-line change made while fixing the test.
- **Evidence:** `git diff --stat a1b2c3d e4f5a6b` (exit 0) lists three files: `src/date.ts`, `src/locale.ts`, `tests/date.test.ts`.
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6758353166
- **Time:** 2026-11-10T03:43:27Z

*What this shows:* The author posts a CORRECTION stating the original and the corrected fact. The original OUTCOME stays unchanged.

### OUTCOME · example/app#12 · Perplexity (example-model-4)

- **Entry ID:** PX-20261110T034328Z
- **Task ID:** example/app#12
- **Type:** OUTCOME
- **Actor:** Perplexity, model example-model-4 (self-declared)
- **Cites:** PX-20261110T034316Z
- **Head commit:** f7a8b9c
- **Result:** completed
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6758353881
- **Time:** 2026-11-10T03:43:29Z

**Assertions**

1. `README.md` now describes the leap-year fix.
   - **Level:** reported

**Open decisions**

- None new. Results reported at e4f5a6b are stale at this head until re-run or carried forward.

*What this shows:* A new head commit lands. Results reported at the older commit are now stale until re-run or carried forward.

### CHECK · example/app#12 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261110T034331Z
- **Task ID:** example/app#12
- **Type:** CHECK
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Cites:** PX-20261110T034316Z, PX-20261110T034328Z
- **Method:** inspected, **Verdict:** carried forward: assertion 1 of PX-20261110T034316Z holds at f7a8b9c, because f7a8b9c changes only `README.md`, which the test suite does not cover.
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6758354573
- **Time:** 2026-11-10T03:43:32Z

*What this shows:* A CHECK carries assertion 1 forward to the new commit with a reason. Assertion 2 is not carried forward, so it stays stale.

### DECISION · example/app#12 · PM (a person)

- **Entry ID:** PM-20261110T034334Z
- **Task ID:** example/app#12
- **Type:** DECISION
- **Actor:** PM, a person (prefix declared in this entry)
- **Cites:** CG-20261110T034320Z
- **Decision:** waive a finding, **Person:** PM, **Posted by:** none, **Reason:** example/app#14:CG-1 is wording only and is tracked as its own task; it does not block the fix.
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6758355278
- **Time:** 2026-11-10T03:43:35Z

*What this shows:* Only a person decides: PM waives the Low finding with a reason. PM is a person's prefix, declared in the entry.

### DECISION · example/app#12 · PM (a person)

- **Entry ID:** PM-20261110T034337Z
- **Task ID:** example/app#12
- **Type:** DECISION
- **Actor:** PM, a person
- **Cites:** PX-20261110T034316Z, PX-20261110T034326Z, PX-20261110T034328Z, CG-20261110T034331Z
- **Decision:** accept, **Person:** PM, **Posted by:** none, **Reason:** the fix is checked at e4f5a6b and carried forward to f7a8b9c, and the corrected file list is on record.
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6758355954
- **Time:** 2026-11-10T03:43:38Z

*What this shows:* PM accepts the work, citing the evidence, the correction and the carry-forward.

### STATUS · ledger:reference-ledger · PM (a person)

- **Entry ID:** PM-20261110T034345Z
- **Task ID:** ledger:reference-ledger
- **Type:** STATUS
- **Actor:** PM, a person
- **Note:** rotation. This ledger takes no new entries; it continues in [Reference ledger, part 2](https://github.com/ShamikM88/check-your-agents-sandbox/issues/2). One task is still open and is carried over there: example/app#15, whose last entry here is CG-20261109T233019Z.
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/1#issuecomment-6758357848
- **Time:** 2026-11-10T03:43:46Z

*What this shows:* Rotation: part 1 takes no new entries. Its last entry links part 2 and names the open task with its last entry ID.

## Part 2

### STATUS · example/app#15 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261110T034348Z
- **Task ID:** example/app#15
- **Type:** STATUS
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Cites:** CG-20261109T233019Z
- **Note:** carry-over from [part 1](https://github.com/ShamikM88/check-your-agents-sandbox/issues/1). The claim CG-20261109T233019Z on example/app#15 is still open and still mine; the task ID and the entry ID are unchanged by the move. Work continues.
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/2#issuecomment-6758358535
- **Time:** 2026-11-10T03:43:49Z

*What this shows:* In part 2, the open task gets a carry-over STATUS with the same task ID, citing the claim's unchanged entry ID.

## Part 3: protocol 0.2 cases

[Protocol 0.2](protocol.md) adds three behaviours parts 1 and 2 do not show. Part 3 states version 0.2 in its opening
post, so it is read with the 0.2 rules.

| Case | Where it happens |
|---|---|
| A takeover adopts delivered work (D2 (a)) | Claude Code reports its pushed fix in CL-20261126T100340Z and goes quiet; once its claim is stale, PX-20261126T101517Z takes it over, and the OUTCOME PX-20261126T101521Z cites that STATUS as the Evidence for the earlier holder's work |
| A DECISION `close` ends a silent holder's claim (D2 (c), D3) | ChatGPT's review lands (CG-20261126T100342Z) but its session ends; PM-20261126T101523Z closes CG-20261126T100333Z, and nobody needs to finish it |
| A claim sets its own check-in time (D1) | CX-20261126T100336Z sets `Check in by: 2 hours` for a long build: it stays open past the ledger's 10 minutes, and is stale once its own time passes |

### CLAIM · example/app#16 · Claude Code (example-model-1)

- **Entry ID:** CL-20261126T100330Z
- **Task ID:** example/app#16
- **Type:** CLAIM
- **Actor:** Claude Code, model example-model-1 (self-declared)
- **Scope:** round the parser's time zone offsets: `src/time.ts` and `tests/time.test.ts`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/80#issuecomment-7188851726
- **Time:** 2026-11-26T10:03:31Z

*What this shows:* Claude Code claims example/app#16.

### CLAIM · example/app#17 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261126T100333Z
- **Task ID:** example/app#17
- **Type:** CLAIM
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Scope:** review the pull request example/app#19
- **Base commit:** b2c3d4e
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/80#issuecomment-7188852856
- **Time:** 2026-11-26T10:03:34Z

*What this shows:* ChatGPT claims a review, example/app#17.

### CLAIM · example/app#18 · Codex (example-model-2)

- **Entry ID:** CX-20261126T100336Z
- **Task ID:** example/app#18
- **Type:** CLAIM
- **Actor:** Codex, model example-model-2 (self-declared)
- **Scope:** rebuild the parser's locale tables: `src/locales/`
- **Base commit:** a1b2c3d
- **Check in by:** 2 hours
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/80#issuecomment-7188854341
- **Time:** 2026-11-26T10:03:38Z

*What this shows:* Codex claims a long build, example/app#18, and sets `Check in by: 2 hours`: until then the ledger's 10-minute interval does not make it stale (D1).

### STATUS · example/app#16 · Claude Code (example-model-1)

- **Entry ID:** CL-20261126T100340Z
- **Task ID:** example/app#16
- **Type:** STATUS
- **Actor:** Claude Code, model example-model-1 (self-declared)
- **Cites:** CL-20261126T100330Z
- **Note:** the fix and its test are pushed to the pull request example/app#19. The OUTCOME is next.
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/80#issuecomment-7188855233
- **Time:** 2026-11-26T10:03:41Z

**Assertions**

1. The fix and its test are in b2c3d4e.
   - **Level:** evidenced
   - **Evidence:** commit b2c3d4e on example/app#19

*What this shows:* Claude Code reports its pushed fix, with the commit as evidence, and then goes quiet before its OUTCOME.

### STATUS · example/app#17 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261126T100342Z
- **Task ID:** example/app#17
- **Type:** STATUS
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Cites:** CG-20261126T100333Z
- **Note:** the review of example/app#19 is posted on the pull request, with no findings.
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/80#issuecomment-7188856123
- **Time:** 2026-11-26T10:03:43Z

*What this shows:* ChatGPT reports its review is posted, and its session ends before an OUTCOME.

### CLAIM · example/app#16 · Perplexity (example-model-4)

- **Entry ID:** PX-20261126T101517Z
- **Task ID:** example/app#16
- **Type:** CLAIM
- **Actor:** Perplexity, model example-model-4 (self-declared)
- **Scope:** finish example/app#16 by adopting the delivered commit b2c3d4e: `src/time.ts` and `tests/time.test.ts`
- **Base commit:** b2c3d4e
- **Supersedes:** CL-20261126T100330Z
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/80#issuecomment-7189115693
- **Time:** 2026-11-26T10:15:19Z

*What this shows:* More than ten minutes after Claude Code's last entry, its claim is stale, and Perplexity takes it over, adopting the delivered commit (D2 (a)).

### OUTCOME · example/app#16 · Perplexity (example-model-4)

- **Entry ID:** PX-20261126T101521Z
- **Task ID:** example/app#16
- **Type:** OUTCOME
- **Actor:** Perplexity, model example-model-4 (self-declared)
- **Cites:** PX-20261126T101517Z, CL-20261126T100340Z
- **Head commit:** b2c3d4e
- **Result:** completed
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/80#issuecomment-7189116823
- **Time:** 2026-11-26T10:15:22Z

**Assertions**

1. The fix and its test are in b2c3d4e, delivered by the earlier holder.
   - **Level:** evidenced
   - **Evidence:** commit b2c3d4e, reported in CL-20261126T100340Z
2. The test suite passes at b2c3d4e.
   - **Level:** evidenced
   - **Evidence:** CI run for b2c3d4e

*What this shows:* Perplexity finishes the task. Its first assertion is about the earlier holder's work, and its evidence is that holder's STATUS (D2 (a)).

### DECISION · example/app#17 · PM (a person)

- **Entry ID:** PM-20261126T101523Z
- **Task ID:** example/app#17
- **Type:** DECISION
- **Actor:** PM, a person (prefix declared in part 1)
- **Cites:** CG-20261126T100333Z, CG-20261126T100342Z
- **Decision:** close, **Person:** PM, **Posted by:** none, **Reason:** the review landed and its session ended before an OUTCOME; nobody needs to finish the task.
- **Source URI:** https://github.com/ShamikM88/check-your-agents-sandbox/issues/80#issuecomment-7189117776
- **Time:** 2026-11-26T10:15:24Z

*What this shows:* A person closes ChatGPT's claim with a DECISION `close`, since nobody needs to finish it (D2 (c), D3).

## How it is checked

- `cya-check entries --exported docs/reference-ledger.md` checks every entry's shape, that each carries its Source URI
  and Time, and that every cited entry ID is defined here.
- `cya-check lifecycle docs/reference-ledger.md testdata/reference-ledger/<name>.expected.json` computes each claim's
  state, the stale results and the findings each DECISION covers, and compares them with the expected state:
  - `final.expected.json`: the state after the last entry;
  - `before-takeover.expected.json`: the state just before the takeover, when Claude Code's claim is stale;
  - `final-v2.expected.json`: a format 2 file that states the final state and also each assertion's level, the CHECK
    that contradicts an assertion with the entry it leaves unchanged, and the rotation (see `docs/checks.md`).
- `cya-check entries --exported --protocol 0.2 docs/reference-ledger.md` checks the whole page as 0.2, and
  `cya-check lifecycle docs/reference-ledger.md testdata/reference-ledger/v02/<name>.expected.json --protocol 0.2`
  compares part 3's two moments with their expected states: `during-the-build.expected.json`, while Codex's own
  check-in time holds the claim open, and `after-the-check-in-time.expected.json`, once it has passed. Read as 0.1,
  the close and the check-in time have no effect: ChatGPT's claim is stale instead of closed, and during the build
  Codex's claim is already stale.
- `cya-check unchanged check docs/reference-ledger.md <snapshot.json>` compares each entry with the live comment it was
  exported from, using a snapshot taken on demand with `cya-check unchanged snapshot` (see `docs/checks.md`, Check 9).
