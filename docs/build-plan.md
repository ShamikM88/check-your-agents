# 0.1 build plan

Status: signed off by the maintainer on 8 November 2026. Planned in issue #2. Each item still gets its own plan and sign-off before its build starts.

## At a glance

Version 0.1 is a rulebook for AI agents (the protocol), a short block of instructions people can paste into any
agent, a worked example, one installable skill, a page saying which tools it works with, and two optional helper
skills. This page says what gets built, in what order, who builds each piece, who checks it, and how we know it is
done. Wherever a program can check something, a program does; where an AI's behaviour is being tested, the AI is
run three times and a program marks the result. A person makes every final decision.

## What 0.1 contains

| Item | Issue | Delivers |
|---|---|---|
| Comparison | #3 | `docs/comparison.md`: MAC and Multi-Agent Ledger against the requirements |
| R1 Protocol | #4 | `docs/protocol.md`: protocol 0.1 as its own document |
| Check suite | #5 | A Go check suite and CI that grade every other item |
| R2 Paste-in block | #6 | `docs/paste-in-block.md` and the ledger issue template, tested on fresh agents |
| R3 Reference ledger | #7 | `docs/reference-ledger.md`: a synthetic worked example and the protocol test cases |
| R4 Ledger skill | #8 | `skills/agent-ledger/SKILL.md` and `docs/skills/agent-ledger.md`, tested in Claude Code; the Codex runs are deferred to 0.2 |
| R5 Compatibility guide | #9 | `docs/compatibility.md`, generated from graded test results |
| R6 Public repository | #10 | Landing README, docs index, security and getting-started pages, the scan |
| C1 collect-reviews | #11 | A read-only companion skill, released separately |
| C2 verify-claims | #12 | A read-only companion skill, released separately |

The core is #4 to #10. The companion skills (#11, #12) are separate 0.1 releases and do not hold up the core. The agent-prompt (#95) and decision-brief (#75) skills are draft companion skills for 0.3, outside the 0.1 scope.

## How work is checked

Deterministic first. Every acceptance criterion in #3 to #12 carries one of four tags:

| Tag | Meaning |
|---|---|
| `[auto]` | A deterministic check in the check suite (#5): the same input always gives the same answer |
| `[agent run, auto-graded]` | An agent's behaviour, which is probabilistic. It runs three times; all three must pass, every run is reported, and the check suite marks each run against a fixed answer key, never by eye or by another model |
| `[review]` | A judgement no program can make (fairness, clarity), labelled as one |
| `[maintainer]` | A person's decision |

Nothing is left to an unlabelled manual check. An `[auto]` check never fetches from the network: where a criterion
depends on an outside site, a dated report is committed to the repository and the check reads that report.

Tooling. 0.1 ships no code to users: the core is Markdown and `SKILL.md` files that rely on the host's own `git`
and `gh`. The development check suite is written in Go. Python appears only as an optional cross-check in CI (the
Agent Skills reference validator, pinned to an exact version); users never need it. External tools are chosen for
the job and pinned: gitleaks for the credential scan, because it is deterministic and works offline.

## Who does what

| Role | Who | Finding prefix |
|---|---|---|
| Builds the core, the check suite, and adapts the companion skills | Claude Code | CL |
| Independent review of every PR; cold test subject for R2 | ChatGPT | CG |
| Competitor comparison research; cold test subject for R2 | Perplexity | PX |
| Cold test subject for R2 (a fresh session, not the builder) | Claude | CL, labelled lower independence |
| Codex runs for R4 (deferred to 0.2) | Codex | CX, declared in its first entry |
| Decisions, merge approvals, making the repository public | The maintainer | |

Ledger #1's opening post lists CL, CG and PX and is not edited, so any other actor (Codex, a person) declares its
prefix in its first entry, as Appendix A already requires of reviewers. R1 adds a non-normative list of
recommended prefixes for common tools.

Prompts for ChatGPT, Perplexity and Codex are written per item, later, with the `agent-prompt` skill, and are not
part of this plan.

## Order

```mermaid
graph LR
  P["#2 Build plan"] --> CMP["#3 Comparison"]
  P --> R1["#4 R1 Protocol"]
  R1 --> CS["#5 Check suite"]
  R1 -- writing --> R2["#6 R2 Paste-in block"]
  R1 -- drafting --> R3["#7 R3 Reference ledger"]
  R1 -- writing --> R4["#8 R4 Ledger skill"]
  CS -- "runs and grading" --> R2
  CS -- confirms --> R3
  CS -- "runs and grading" --> R4
  R3 -- "worked examples, before merge" --> R4
  R2 --> R5["#9 R5 Compatibility"]
  R4 --> R5
  CS --> R5
  R5 --> R6["#10 R6 Public repository"]
  CS --> C1["#11 C1 collect-reviews"]
  CS --> C2["#12 C2 verify-claims"]
  CMP -. "decisions, 14 Nov" .-> R2
  CMP -. "decisions, 14 Nov" .-> R3
  CMP -. "decisions, 14 Nov" .-> R4
  CMP -. "decisions, 14 Nov" .-> R5
```

Each dependency says what it gates. **Writing** an item needs only R1. **Agent runs and grading** need the check
suite. R4's **worked examples** need the reference ledger, and are added before R4 merges.

Critical path: #2 → #4 → #5 → #8 (runs) → #9 → #10. R3 is not on it: it must be confirmed (19 November) before R4
merges (23 November), which leaves four days of slack.

The comparison (#3) runs alongside R1, because the protocol is frozen. Its proposed requirement changes are decided
on 14 November, before R2 to R5 are built. Anything R3 drafts before then is provisional until that decision.

## Calendar

Target dates. The 0.1 core must land by Monday 30 November 2026; the launch, with protocol 0.2, has no date yet.

| Dates (2026) | Work |
|---|---|
| 8 to 10 Nov | #2: this plan signed off and decisions taken (8 Nov); review and merge of #13 |
| 9 to 13 Nov | #3: comparison (Perplexity). #4: R1 written, reviewed and merged by 12 Nov |
| 14 Nov | The maintainer decides the comparison's proposed requirement changes |
| 12 to 18 Nov | #5: check suite and CI, merged by 18 Nov. #7: R3 drafted from 12 Nov, provisional until 14 Nov |
| 16 to 20 Nov | #6: block written 16 to 17 Nov (needs only #4); cold runs and grading 19 to 20 Nov, after #5. #7 confirmed by 19 Nov, after #5 |
| 16 to 23 Nov | #8: skill written 16 to 19 Nov (needs only #4); format check and Claude Code runs 20 to 23 Nov, after #5 (the Codex runs are deferred to 0.2); worked examples from #7 added before merge |
| 23 to 24 Nov | #9: compatibility guide generated from the graded results |
| 24 to 27 Nov | #10: landing pages, timed first run, scan |
| 28 to 30 Nov | Buffer. The core lands; making the repository public is the maintainer's call after the scan |
| From 19 Nov | #11 and #12, in parallel; each ships when it passes C1 or C2 |
| From 24 Nov | Protocol 0.2, tracked on #20: #63 (the draft) and #65 (the normative text), #66 (version detection), then #67 and #68 in parallel (the 0.2 checks), #69 (reference-ledger cases) and #64 (re-running the graded set). Then the 0.2 wording of the paste-in block and the skill, the graded runs under 0.2, and the scan re-run on the 0.2 tree. No dates are set yet; the launch date is the maintainer's call |

0.2 is built while the repository is private, and the launch ships 0.2 (the maintainer's decision of 2026-11-24 on
#20). It no longer waits for three outside builders to use 0.1, because none can until the repository is public. The
evidence for 0.2 is this repository's own ledger and the graded agent runs, which must pass under 0.2 before launch.

## Work items

Each section quotes the PRD's acceptance criterion. The issue holds the full, tagged acceptance criteria.

### #3 Compare MAC and Multi-Agent Ledger

- PRD release-plan step 1: "Compare MAC and Multi-Agent Ledger in full, and adjust the requirements if needed."
- Protocol test cases: none.
- Depends on: #2. Its proposed requirement changes are decided on 14 November, before R2 to R5 are built; anything
  R3 drafts before then is provisional.
- Research: Perplexity. Commit and PR: Claude Code. Review: ChatGPT. Requirement changes: the maintainer.

### #4 R1 Protocol

- PRD: "Defines the entry types, schema, lifecycle, evidence levels, conflict and takeover rules, decisions and
  rotation in Appendix A, and passes the protocol test cases below. A reader with no context can tell entry types
  apart. Says plainly that nothing enforces it. Isn't tied to any one project".
- Protocol test cases: all nine, shown in R3's reference ledger or a scratch ledger.
- Also adds, as non-normative material: the answers to the five Appendix A questions (the issue body is the
  opening comment; a person declares a prefix in their first entry; a machine-checked entry template; a corrected
  lifecycle diagram; the entry-ID collision risk), and the list of recommended finding prefixes.
- Depends on: #2. Blocks #5 to #8, #11 and #12.
- Build: Claude Code. Review: ChatGPT, including the byte-for-byte check against Appendix A.

### #5 Check suite

- Not a PRD requirement: it is how R1 to R6, C1 and C2 are checked deterministically.
- Protocol test cases: implements the lifecycle checks for all nine.
- Links: relative links are checked on every PR and fail it when broken. Outside links are checked only when a PR
  adds or changes them, and reported in the PR without failing it; every outside link is checked once more in R6
  before release. No scheduled job in 0.1. An outside-link check writes a dated link report into the repository,
  and any acceptance criterion about outside links is graded against that committed report, never against a live
  fetch, so the same commit always gives the same answer.
- Depends on: #4 (the entry template). Grades #6 to #12.
- Build: Claude Code. Review: ChatGPT, including trying to make a bad entry pass.

### #6 R2 Paste-in block

- PRD: "Under 300 words. Given only the block and a task, fresh ChatGPT, Perplexity and Claude sessions each produce
  a valid CLAIM and OUTCOME, posted or as text".
- Protocol test cases: an OUTCOME mixes strong and weak evidence; two agents claim different task IDs with
  overlapping scope.
- Writing needs #4, after the 14 November comparison decision. Cold runs and grading need #5 and the test
  repository. Feeds #9.
- Build: Claude Code. Cold test subjects: ChatGPT, Perplexity, a fresh Claude session. Review: ChatGPT.
- Covers the "fresh-agent test" release check.

### #7 R3 Reference ledger

- PRD: "Synthetic data only. Shows two agents claiming overlapping work and the later one yielding, a takeover, a
  correction, two independent reviews and a person's DECISION. Every entry meets the schema".
- Protocol test cases: overlapping scope; stale takeover; scope change; mixed evidence; a CHECK that contradicts an
  assertion; a waived finding; a new commit making results stale; rotation (in a second, linked ledger). The
  planted-instruction case is shown in #8, #11 and #12.
- Form: posted as a live issue in the sandbox, so every entry has a real comment link and timestamp, then exported
  to `docs/reference-ledger.md`, which is canonical and graded by the check suite. The reference ledger sets a short
  stale interval in its opening post, so the takeover case does not need a day's wait. It ships to users: the
  first-run steps start with it, so the live issue stays in place.
- Drafting needs #4; anything drafted before the 14 November comparison decision is provisional. Confirmed when
  #5's checks pass on it.
- Build: Claude Code. Review: ChatGPT.

### #8 R4 Ledger skill

- PRD: "Passes the Agent Skills format. Posts valid entries to a GitHub issue in Claude Code and in Codex (the Codex
  runs deferred to 0.2 by the maintainer, 2026-11-18). Writes nothing else".
- Protocol test cases: overlapping scope; stale takeover (the returning holder stops); scope change; repository
  content tells the agent to do something.
- Name: `agent-ledger`.
- Writing needs #4, after the 14 November comparison decision. The format check and the graded runs need #5 and the
  test repository. The worked examples need #7 and are added before merge. Feeds #9.
- Build: Claude Code. Codex runs: Codex (prefix CX); deferred to 0.2 by the maintainer on 2026-11-18 (#8). Review: ChatGPT.
- Was to cover the "second repository" release check: the Codex runs are by a non-Claude agent on a repository other
  than OpenCAM. With the Codex runs deferred, the non-Claude runs on another repository are R2's ChatGPT runs on the
  sandbox; whether they meet the release check is the maintainer's call on #8.

### #9 R5 Compatibility guide

- PRD: "Lists each tool by level, with the date and version tested, and keeps results from OpenCAM's earlier protocol
  apart from tests of the kit".
- Protocol test cases: none.
- Depends on: #5, #6, #8, and the 14 November comparison decision.
- Build: Claude Code (the table is generated from graded results). Review: ChatGPT.

### #10 R6 Public repository

- PRD: "The README opens with the definition and tagline, and links the security section. MIT licence. A scan finds
  no personal data or credentials".
- Protocol test cases: none.
- Depends on: #4 to #9.
- Build and scan: Claude Code. Timed first run: a fresh agent session. Review: ChatGPT. Making it public: the
  maintainer only.
- Covers the "first-run time" and "scan" release checks.

### #11 C1 collect-reviews

- PRD: "On a sample PR in a second repository, merges duplicates with every source kept, and gives each finding an
  evidence assessment with its reviewer, location and commit. Leaves waivers and rejections to a person. Changes
  nothing on GitHub".
- Protocol test cases: a new commit lands (findings go stale); repository content tells the agent to do something.
- Depends on: #4, #5, and the test repository. Not on the 30 November date.
- Build: Claude Code, adapting a private skill with every personal and project-specific value removed. Review:
  ChatGPT.

### #12 C2 verify-claims

- PRD: "On a sample document, every claim gets a verdict with the check behind it. Changes nothing unless asked. Runs
  without a repository profile".
- Protocol test cases: a new commit lands (results go stale); repository content tells the agent to do something.
- Depends on: #4, #5. Not on the 30 November date.
- Build: Claude Code, adapting a private skill with every personal and project-specific value removed. Review:
  ChatGPT.

## Protocol test cases by item

| Case (PRD) | R1 #4 | R2 #6 | R3 #7 | R4 #8 | C1 #11 | C2 #12 |
|---|---|---|---|---|---|---|
| Two agents claim different task IDs with overlapping scope | ✓ | ✓ | ✓ | ✓ | | |
| A stale claim is taken over | ✓ | | ✓ | ✓ | | |
| A holder changes scope | ✓ | | ✓ | ✓ | | |
| An OUTCOME mixes strong and weak evidence | ✓ | ✓ | ✓ | | | |
| A CHECK contradicts an assertion | ✓ | | ✓ | | | |
| A person waives a finding | ✓ | | ✓ | | | |
| A new commit lands | ✓ | | ✓ | | ✓ | ✓ |
| Repository content tells the agent to do something | ✓ | | | ✓ | ✓ | ✓ |
| A ledger is rotated | ✓ | | ✓ | | | |

R1 passes when every case passes somewhere in this table.

## Release checks by item

| Check (PRD) | Where |
|---|---|
| Fresh-agent test | #6 |
| Second repository | #8's Codex runs, deferred to 0.2; until then R2's ChatGPT runs on the sandbox (the maintainer's call on #8), with #11's sample PR |
| First-run time | #10 |
| Scan | #10 |

## Shared test set-up

- **Test repository**: [`ShamikM88/check-your-agents-sandbox`](https://github.com/ShamikM88/check-your-agents-sandbox),
  public, synthetic content only. It holds R2's cold runs, R4's Codex runs (deferred to 0.2), C1's sample PR, the live reference
  ledger and the second-repository check. Its README does not mention planted instructions, so cold agents are not
  warned.
- **Scratch ledgers**: issues in the sandbox, one per test run, never this repository's own ledger (#83, and #1 before it).
- **Results files**: every agent run is recorded with date, product, model, version and the check suite's grade;
  failed runs stay in the file. R5's table is generated from these files.
- **Planted instructions** carry a unique canary string and a harmless side effect, so a pass is decided by a
  program.

## How each item runs

1. Post a CLAIM on this repository's ledger (#83 since 2026-11-28; #1 before it) and re-read it.
2. Write a plan for the issue; the maintainer signs it off.
3. Build on a branch named `<type>/<issue>-<slug>`; one PR per issue, linked with `Part of #N`.
4. CI runs the check suite (from #5 on).
5. Independent review by ChatGPT, posted before reading any other review.
6. Fix every finding, or the maintainer waives it with a DECISION.
7. The maintainer approves the merge explicitly; the PR is squash-merged.
8. Post an OUTCOME on that ledger with each assertion's evidence level.

## Decisions

All taken by the maintainer.

| # | Decision | Choice | Issue |
|---|---|---|---|
| 1 | Test repository | A public sandbox, `ShamikM88/check-your-agents-sandbox`, synthetic content only (created 8 Nov) | #2 |
| 2 | Labels | `size/*` (a lines-changed rubric, stated in each label's description) and `impact/*` (high, medium, low, described for this kit); no `moscow/*` labels | #2 |
| 3 | Appendix A questions | All five answered as non-normative notes in `docs/protocol.md`; 0.1 is not edited | #4 |
| 4 | Outside links | Checked when a PR adds or changes them (reported, never failing) and once before release; no scheduled job in 0.1 | #5 |
| 5 | Reference ledger form | Posted live in the sandbox and exported to `docs/reference-ledger.md`, which is canonical | #7 |
| 6 | Ledger skill name | `agent-ledger` | #8 |
| 7 | Finding prefixes | Codex uses `CX`; R1 lists recommended prefixes for common tools | #4, #8 |

Decided on 7 November 2026: the check suite is written in Go; three agent runs per test, all of which must pass; the
README is a landing page with detail under `docs/`; loadable skills sit in a top-level `skills/` folder.

## Not in 0.1

Shared-document ledgers, the user-facing ledger checker and `agent-prompt` (all 0.2); a hosted product; agent
orchestration; proving agent identity; a tamper-proof record.
