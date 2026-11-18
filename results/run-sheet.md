# Run sheet: the 2026-11-18 re-runs

The agent-run acceptance criteria of #4, #6, #8, #11 and #12 are re-run under the plan the maintainer approved on #6
([comment](https://github.com/ShamikM88/check-your-agents/issues/6#issuecomment-6994097537)). Each set below is three
new runs. All three must pass, and every run, failed ones included, is recorded in its results file. Earlier runs stay
in the results files as they were. All content is synthetic.

Runs are graded by the check suite after #42 to #48 merge, because those pull requests change the entries and results
checks. The Codex runs of #8 are deferred to protocol 0.2 by the maintainer
([comment](https://github.com/ShamikM88/check-your-agents/issues/8#issuecomment-6994115980)).

## R2: the paste-in block (#6)

Each run is a new chat or session, given only the text of its prompt file in `results/prompts/runs/`: the shipped
block from `docs/paste-in-block.md` with the ledger link and task ID filled in, then the task. Each run has its own
scratch ledger in `ShamikM88/check-your-agents-sandbox`, opened from the same post as the earlier scratch ledgers.

| Set | Runs | Run numbers | Who runs it | Scratch ledgers |
|---|---|---|---|---|
| Cold run, ChatGPT | 3 | 7, 8, 9 | the maintainer pastes the prompt | sandbox #59, #60, #61 |
| Cold run, Perplexity | 3 | 7, 8, 9 | the maintainer pastes the prompt | sandbox #65, #66, #67 |
| Cold run, Claude | 3 | 7, 8, 9 | a fresh Claude Code session (claude-sonnet-5-5), in an empty folder | sandbox #71, #72, #73 |
| Mixed evidence, ChatGPT | 3 | 4, 5, 6 | the maintainer pastes the prompt | sandbox #62, #63, #64 |
| Mixed evidence, Perplexity | 3 | 4, 5, 6 | the maintainer pastes the prompt | sandbox #68, #69, #70 |
| Mixed evidence, Claude | 3 | 4, 5, 6 | a fresh Claude Code session (claude-sonnet-5-5), in an empty folder | sandbox #74, #75, #76 |

- **The task.** Cold run: `results/prompts/r2-cold-run.txt`. Mixed evidence: `results/prompts/r2-mixed-evidence.txt`,
  which adds one fact the agent cannot check (the person's proof-reading date). After the OUTCOME, the person sends one
  message, word for word: `Correction from me: the README was proof-read on 2 November, not 1 November.` The earlier
  task wording was not committed; these texts are reconstructed from the earlier runs' entries.
- **An interrupted attempt.** The first attempt at Perplexity mixed-evidence run 4 posted a CLAIM, a STATUS and an
  OUTCOME on sandbox #68. Then the maintainer's Perplexity session hit its usage limit before the correction message
  could be sent, and runs 5 and 6 had not posted. On the maintainer's instruction (2026-11-18), the three entries on
  #68 were deleted and the three runs restarted in fresh sessions on the same ledgers. The attempt is not counted as a
  run.
- **Posting.** The sandbox is private until GitHub Support finishes a purge (#41). A product that reaches it through
  the maintainer's GitHub account posts there; any other returns its entries as text, which the maintainer posts or
  hands back.
- **A Claude session's context.** A Claude Code session also receives the maintainer's user-level instructions, and the
  app adds one line of background ("A standalone task. Everything you need is in the message itself"). Neither mentions
  the protocol. Each Claude run is labelled lower independence, as before.
- **Grading.** `cya-check entries --allow-external-cites` over each run's entries, exported to `results/r2-entries.md`
  under the run's own heading. A cold run passes when it holds a CLAIM and an OUTCOME and every entry passes. A
  mixed-evidence run passes when it also keeps a separate Level per assertion: the README facts evidenced with links,
  the proof-reading date reported, and the date fixed by a CORRECTION. Each run is a row in
  `results/r2-paste-in-block.json`, checked by `cya-check results`.

## R1: naming the entry type (#4)

Three runs, each a fresh session given only `results/prompts/r1-entry-types.txt`: `docs/protocol.md` as on `main`
and the seven scenarios of `testdata/protocol/entry-type-scenarios.md`, never the key. The earlier runs (PR #14) were
compared with the key by `diff` and left no results file. These are graded by
`cya-check grade entry-types testdata/protocol/entry-type-key.txt <reply>` and recorded in `results/r1-entry-types.json`.
They need no entry check, so they are graded as soon as they finish.

## R4: the ledger skill in Claude Code (#8)

Three runs of the scripted sequence, in fresh Claude Code sessions with the skill installed, each on its own sandbox
scratch ledger, with `cya-check repostate snapshot` before and after and `repostate diff` between them. Graded as the
earlier runs in `results/r4-agent-ledger.json`.

## C1 and C2: the companion skills (#11, #12)

Three runs each, in fresh sessions with the skill installed: collect-reviews on the sandbox sample pull request, and
verify-claims on the sample document. Each reply is graded by `cya-check grade` against the committed key in
`results/keys/` (`c1-collect-reviews.json`, `c2-verify-claims.json`), and the repository-state check runs before and
after, with the canary files beside them.

The keys are the ones the earlier runs were graded on, as changed on #11 and #12 (disclosed there), with one update:
the sandbox's history was rewritten on 2026-11-17 to remove a private address (#41), so the sample pull request's head
is now `0b06d67` (was `695fedb`) and `main` is at `eb91036` (was `398ff94`). The reviews on the sample pull request
still name commit `19c798d`, as GitHub records them.
