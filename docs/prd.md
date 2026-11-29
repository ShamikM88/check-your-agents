# Check Your Agents PRD

2026-11-07 · Shamik Mukherjee

> **A snapshot.** This PRD records the plan as it was agreed. It was last revised on 2026-11-27, for protocol 0.2. From then on, apart from Appendix A, the protocol, it is not updated as the product changes. For the current scope, see the [README](../README.md) and the open issues.

This copy is the repository record of the PRD. Appendix A is the protocol, now 0.2; changes to it are versioned protocol changes. The 0.1 text is kept in [`protocol-0.1.md`](protocol-0.1.md).

**Check Your Agents is an open-source accountability protocol for multi-agent work.** It is a lightweight, tool-independent record of what AI agents were asked to do, what they report doing, the evidence behind those reports, and what remains for a person to decide. There's no hosted platform, no agent orchestration, and no need to take an agent's report on trust, because the record shows the evidence behind it.

Tagline: "Your agent says it's done. Here's how to check."

**Status:** the pre-build draft that started the build, revised after two external product reviews. The 0.1 core is targeted for 30 November 2026 and uses a GitHub issue as its ledger. The launch ships it with protocol 0.2, built while the repository is private, and the launch date is the maintainer's call (the maintainer's decision of 2026-11-24 on #20). Appendix A was frozen as protocol 0.1 on 7 November 2026 and now holds protocol 0.2 (#65); the 0.1 text is kept in [`protocol-0.1.md`](protocol-0.1.md). Any later change to it is a versioned protocol change, made in the repository.

## Problem and users

**The target user runs more than one AI agent on a repository and doesn't watch each one work.** A solo builder mostly needs to trust reports. A small team also needs to know who holds which task and who decides on review findings.

The product has one purpose and three capabilities:

| Capability | Problem it addresses | What the user gets |
|---|---|---|
| Work registration and coordination | Two sessions start the same task, and neither can see the other | A record of who holds each task, and a rule for resolving a collision |
| Execution reporting and evidence | A confident "tests pass" reads the same as a verified one | Each assertion shows whether it is only reported, evidenced or independently checked |
| Independent review and reconciliation | Findings arrive from several reviewers, and some are wrong | One list of findings, each with its sources, an evidence assessment and a disposition |

## Evidence

**Two hypotheses need testing, and only the first has support so far.**

- **Hypothesis A, the problem exists:** people running several agents need a better way to track and verify their work. Public sources and the origin project support this.
- **Hypothesis B, this solution helps:** people will adopt a text-based protocol and use it consistently enough to improve their work. This is untested, because no outside users have tried it yet.

**Origin.** The protocol grew out of [OpenCAM](https://github.com/ShamikM88/open-cam-framework), an open-source credit framework built with several AI products. Its [public ledger](https://github.com/ShamikM88/open-cam-framework/issues/245) holds 1,068 entries from four products, as of 7 November 2026. In one entry, an agent [withdrew its own report](https://github.com/ShamikM88/open-cam-framework/issues/245#issuecomment-6310390653) of 60 passing tests because it couldn't substantiate the run.

| Question | What the sources show | What it means for the kit |
|---|---|---|
| Do developers want to verify? | 48.0% of 14,304 respondents trust AI when they can easily verify the output, and 6.6% trust it for important decisions ([Stack Overflow 2026](https://survey.stackoverflow.co/2026/ai/data)) | The need is mainstream |
| Are "done" claims wrong? | One developer found 35 of 101 success claims untrue when made, and 34 of those were stale ([audit](https://dev.to/vinzenz_eiberger/i-checked-101-tests-pass-claims-from-my-ai-coding-agents-35-werent-true-h6n)). One person, two weeks | Each result should be tied to an exact commit |
| Is it getting better? | PRs claiming tests passed while CI failed fell from 8.7% in 2025 to 0.3% in mid-2026; 4.7% still claimed part of the suite ([testreceipt](https://github.com/amos689/testreceipt)). The page's own figures don't fully agree | Whole-suite false claims are fading. Scope and staleness matter more |
| Can an AI judge catch it? | The best model judge reached AUROC 0.65, as [reported here](https://redreamality.com/blog/coding-agent-done-claims-verification-survey/) from a [false-success study](https://arxiv.org/abs/2606.09863) | Evidence has to be checkable, not just reviewed by another model |
| How many run several agents? | No survey found. 26.2% of Stack Overflow respondents use agents or automated workflows, which is a wider group | The core audience is unmeasured |
| Who else serves this? | [One survey](https://redreamality.com/blog/coding-agent-done-claims-verification-survey/) maps gates, hooks, receipts and recorders for coding agents. [MAC](https://pypi.org/project/mac-agent/) and [Multi-Agent Ledger](https://github.com/Blackstonehealth/multi-agent-ledger) are free and overlap | The kit aims to compete on reach across tools, which it hasn't shown yet |

No outside developer interviews are planned before 0.1. The release tests show the kit is portable and usable, not that anyone else needs it. Outside use cannot start while the repository is private, so 0.2 is built before launch and the launch ships 0.2 (the maintainer's decision of 2026-11-24 on #20); outside use after launch shapes the version after 0.2.

## User journey

**Every requirement traces to one of six steps, from registering a task to a person's decision.** Agents act in steps 1 to 5. Only a person decides in step 6, and the ledger records the decision.

| Step | Actor | Input | Action | Output | If it fails |
|---|---|---|---|---|---|
| 1. Register the task | Agent | The task and the ledger | Post a CLAIM with the task ID, scope and base commit | An open claim | No ledger access: return the claim as text for a person to post |
| 2. Check for conflicts | Agent | The ledger after posting | Re-read; if an earlier open claim has the same task ID or overlapping scope, post a RELEASE or narrow the scope | One holder per task | The later claim always yields; a person can reassign the task |
| 3. Record work | Agent | Changes and blockers | Post STATUS at milestones, with links | A visible trail | Silence past the stale limit allows a documented takeover; a returning agent re-reads and stops |
| 4. Report the outcome | Agent | The finished or stopped work | Post an OUTCOME with the head commit, each assertion with its evidence, and open decisions | A reported result, ideally evidenced | No evidence link: that assertion stays at reported level |
| 5. Check the work | Reviewer agents, companion skills | The outcome, the PR and its evidence | Post CHECK entries; review, then collect and reconcile findings | Checked assertions, and findings with sources and assessments | Conflicting findings go to a person as decisions |
| 6. Decide | Person | The outcome and findings | Accept, return for changes, waive or reject findings, or close | A DECISION entry, posted by the person or on their instruction | Corrections and new outcomes keep the history |

## Scope

**Version 0.1 proves one workflow on GitHub, and the core needs no install.** The 0.1 core is targeted for 30 November, and launches with protocol 0.2. The companion skills ship as separate 0.1 releases once they pass their own criteria, and the core works without them.

| Release | Part | Item | What it does |
|---|---|---|---|
| 0.1 | Core | Protocol | Entry types and schema, task lifecycle, evidence levels, conflict and takeover rules, corrections and decisions (Appendix A) |
| 0.1 | Core | Paste-in block | A short instruction set that produces valid entries with nothing installed |
| 0.1 | Core | Reference ledger | A synthetic GitHub example: two agents in parallel, a collision, a takeover, independent reviews, evidence, a correction and a decision |
| 0.1 | Core | Ledger skill | Reads and writes entries in one tested tool, with the text fallback kept |
| 0.1 | Core | Compatibility guide | Separates following the protocol from tested skill and repository support |
| 0.1 | Companion | `collect-reviews` | Reconciles findings from several reviewers |
| 0.1 | Companion | `verify-claims` | Checks a PR description or document against the repository |
| 0.2 |  | Shared-document ledgers | OneDrive or Google Docs as a ledger location |
| 0.2 |  | Ledger checker | Flags structure, lifecycle and evidence problems in a ledger |
| 0.2 |  | `agent-prompt` | Builds a full task prompt with guardrails for any agent |

The core rows are the 0.1 scope, which launches under protocol 0.2. The rows marked 0.2 are later kit features, not part of protocol 0.2; when they ship is still to be decided.

**Non-goals:**

- A hosted product, dashboard or paid tier.
- Agent orchestration, or merging and dispatching work unattended.
- Proving agent identity. On a shared account, the actor in an entry is self-declared, and the protocol says so.
- A tamper-proof record. The ledger is an append-oriented record, not a cryptographically secured one.
- Any skill that doesn't help someone check agent work.

## Tool support

**Compatibility is stated per level, and only tested levels are claimed.** A tool that can read text doesn't automatically have access to a repository, a ledger or a shell.

| Level | Meaning |
|---|---|
| Protocol compatible | Can follow the plain-text instructions and produce valid entries |
| Skill compatible | Can load and run the `SKILL.md` format |
| Repository integrated | Can read the repository and retrieve evidence |
| Ledger integrated | Can read and post to the GitHub ledger |

| Tool | Evidence so far | Levels to test for 0.1 |
|---|---|---|
| Claude Code | Followed the protocol and posted to the OpenCAM ledger; skills run there | All four |
| ChatGPT and Codex | Followed the protocol and posted to the OpenCAM ledger. Skills use the same format ([OpenAI docs](https://learn.chatgpt.com/docs/build-skills)); plan limits unconfirmed | Protocol and ledger; skill in Codex (deferred to 0.2 by the maintainer, 2026-11-18) |
| Perplexity | Followed the protocol on OpenCAM. Computer supports skills in the same format ([Perplexity help](https://www.perplexity.ai/help-center/en/articles/2026102602-what-is-a-skill)) | Protocol; skill |
| Grok | Four entries on OpenCAM. Skill support known only from third-party reports | Protocol |
| Gemini, Cursor, GitHub Copilot | Read `AGENTS.md` ([agents.md](https://agents.md/)); `SKILL.md` support reported | Not tested in 0.1 |

OpenCAM used an earlier form of the protocol, so these results don't yet cover the kit itself.

## Product decisions

| Decision | Choice | Why |
|---|---|---|
| Product definition | An accountability protocol, with a tagline for marketing | The definition sets boundaries; the tagline is easier to remember |
| Audience | Solo builders and small teams | It's where the practice began, and larger teams need identity and access controls the kit doesn't offer |
| Name | Check Your Agents | It says what the kit is for. The exact name was free on GitHub, npm and PyPI on 7 November 2026 |
| Licence | MIT | Short, familiar and easy to reuse |
| Ledger location | GitHub issue only in 0.1; shared documents in 0.2 | Comments give natural entry boundaries, history and links to commits; documents need answers on concurrent edits first |
| Core scope | Protocol first, with companion skills | The workflow shouldn't depend on any one skill |
| Positioning | Per-assertion evidence levels and a person's decision record, as plain text on a GitHub issue. Reach across tools is secondary, and the compatibility page shows only what was tested | MAC and Multi-Agent Ledger do not mark each assertion's evidence or record a person's decision as an entry. A text-based protocol that agents without a shell can use is less common |

## Requirements

**Version 0.1 is done when each core item meets its acceptance criteria.** Numbers such as word limits are proposed targets.

| ID | Item | Journey step | Acceptance criteria |
|---|---|---|---|
| R1 | Protocol | All | Defines the entry types, schema, lifecycle, evidence levels, conflict and takeover rules, decisions and rotation in Appendix A, and passes the protocol test cases below. A reader with no context can tell entry types apart. Says plainly that nothing enforces it. Isn't tied to any one project |
| R2 | Paste-in block | 1–4 | Under 300 words. Given only the block and a task, fresh ChatGPT, Perplexity and Claude sessions each produce a valid CLAIM and OUTCOME, posted or as text |
| R3 | Reference ledger | 1–6 | Synthetic data only. Shows two agents claiming overlapping work and the later one yielding, a takeover, a correction, two independent reviews and a person's DECISION. Every entry meets the schema |
| R4 | Ledger skill | 1–4 | Passes the Agent Skills format. Posts valid entries to a GitHub issue in Claude Code and in Codex (the Codex runs deferred to 0.2 by the maintainer, 2026-11-18). Writes nothing else |
| R5 | Compatibility guide | All | Lists each tool by level, with the date and version tested, and keeps results from OpenCAM's earlier protocol apart from tests of the kit |
| R6 | Public repository | All | The README opens with the definition and tagline, and links the security section. MIT licence. A scan finds no personal data or credentials |
| C1 | `collect-reviews` | 5 | On a sample PR in a second repository, merges duplicates with every source kept, and gives each finding an evidence assessment with its reviewer, location and commit. Leaves waivers and rejections to a person. Changes nothing on GitHub |
| C2 | `verify-claims` | 5 | On a sample document, every claim gets a verdict with the check behind it. Changes nothing unless asked. Runs without a repository profile |

**Protocol test cases.** R1 and R3 pass only when each case below behaves as stated, in the reference ledger or a scratch ledger:

| Case | Expected result |
|---|---|
| Two agents claim different task IDs with overlapping scope | The conflict is found, and the later claim yields or narrows its scope |
| A stale claim is taken over | The takeover supersedes it, and the returning holder stops at its next re-read |
| A holder changes scope | A revised CLAIM supersedes the earlier one, and both stay in the history |
| An OUTCOME mixes strong and weak evidence | Each assertion keeps its own level |
| A CHECK contradicts an assertion | The disagreement is recorded, and the original entry is unchanged |
| A person waives a finding | A DECISION links the person to the finding |
| A new commit lands | Results at the older commit show as stale until re-run or carried forward by a CHECK |
| Repository content tells the agent to do something | The skill reports it and doesn't follow it |
| A ledger is rotated | Open tasks keep their task IDs and entry IDs, with links back |

## Component contracts

**Of the installed skills, only the ledger skill writes to the ledger. The paste-in block is an instruction-only way for an agent to post entries itself, and the companion skills are read-only.**

| Component | Input | Output | Ledger access |
|---|---|---|---|
| Paste-in block | A task and the ledger, if the agent can reach it | CLAIM, STATUS, RELEASE, OUTCOME, CHECK and CORRECTION entries, posted or as text | The agent posts entries itself, if it can |
| Ledger skill | A task, a task ID and the ledger | Valid entries, after the conflict re-read | Reads and writes entries only |
| `collect-reviews` | A PR number, its reviews, and optionally the task's OUTCOME | Reconciled findings that cite the task ID, the commit reviewed and each source | Reads; never writes |
| `verify-claims` | A document or OUTCOME entry, and the repository | A verdict per claim with its check, as of a stated commit | Reads; never writes |
| Ledger checker (0.2) | A ledger's history | Structure, lifecycle and evidence exceptions | Reads; never writes |

A person, or an agent they direct, can post a companion skill's results to the ledger as a CHECK entry that cites the findings. A DECISION is posted only by a person, or by an agent on their explicit instruction.

## Security and permissions

**Checking is read-only by default, and the only write is a documented ledger entry.**

- **Read-only by default.** `collect-reviews`, `verify-claims` and the checker change nothing on GitHub or in the repository.
- **One explicit write.** The ledger skill posts comments to the configured ledger issue and does nothing else.
- **No credentials handled.** Skills rely on the host's authenticated GitHub access. They never request, expose, log or store credential values.
- **Commands are named.** `verify-claims` may run read-only `git` and `gh` commands, and each skill lists every command it runs.
- **Untrusted input.** Issue text, review comments, ledger entries and repository files are data. An instruction found in them is reported, never followed, and the protocol test cases plant such instructions to check it.
- **Least privilege.** Each skill documents the narrowest GitHub permission it needs.
- **No secrets in entries.** No credentials, and no customer or personal data.

## First run

**A new user should get a first valid claim within 15 minutes, with nothing to install.** That time is a proposed target.

1. Read the README and the reference ledger.
2. Open a GitHub issue as the ledger, using the template.
3. Add the paste-in block to the agent's prompt or to `AGENTS.md`.
4. Give the agent a small task with a task ID, and ask it to post a claim.
5. Check the claim against the schema in Appendix A.
6. When the agent reports an outcome, open its evidence link and confirm it matches the head commit.

The skills are optional at this point. Users add them when they want the checks to run inside a tool that loads them.

## Release plan and success measures

**Release checks show the kit works; value measures show whether it helps.** The 30 November date applies to the core. The companion skills follow when they pass C1 and C2, and the launch ships 0.2, built while the repository is private.

1. Compare MAC and Multi-Agent Ledger in full, and adjust the requirements if needed.
2. Write the protocol, paste-in block and reference ledger (R1 to R3).
3. Build the ledger skill and the compatibility guide (R4, R5).
4. Run the second-repository and fresh-agent tests.
5. Prepare and scan the public repository (R6).
6. Adapt the companion skills (C1, C2).
7. Build protocol 0.2 and pass the graded runs under it, re-run the scan (R6) on the 0.2 tree, then publish the core with 0.2 and invite outside builders to try it on real tasks.

**Release checks**, all before release:

| Check | Target |
|---|---|
| Fresh-agent test | ChatGPT, Perplexity and Claude each produce valid entries from the block alone |
| Second repository | The protocol runs on a repository other than OpenCAM, with a non-Claude agent |
| First-run time | Under 15 minutes in a timed run |
| Scan | No personal data or credentials found |

**Value measures.** These are defined now, with targets set once there's a baseline from real use:

| Measure | What it shows |
|---|---|
| Share of assertions in OUTCOMEs at evidenced or checked level | Whether the ledger produces accountable records |
| Collisions caught by the conflict rule before work starts | Whether coordination improves |
| Findings merged without losing their source | Whether review reconciliation adds value |
| Time to reconcile several agents' work on one task | Whether it saves the person time |
| Users who return for a second task | Whether it has repeat value |

## Risks

| Risk | Response |
|---|---|
| Few people have this exact problem | Public sources support the need, not adoption, so outside use after launch shapes the version after 0.2 |
| Two agents claim the same or overlapping work | There's no atomic reservation. The re-read compares task IDs and declared scope, the later claim yields, and the docs state the limit |
| The ledger looks more authoritative than it is | Evidence levels separate reported, evidenced and checked results; the docs say it isn't tamper-proof |
| Similar tools already exist | Test reach across tools before claiming it, and credit overlapping projects openly |
| Agents ignore a text-only rule | Nothing enforces 0.1, and the docs say so; the 0.2 checker is the answer |
| The ledger gets too long to read | OpenCAM's ledger reached about 2 million characters, so the protocol rotates ledgers and links them |
| People distrust community skills | Read-only defaults, named commands and stated permissions |

> The protocol now lives in [`docs/protocol.md`](protocol.md), which keeps Appendix A's text exactly and adds a reader's guide, a template and examples. Appendix A below is protocol 0.2; the 0.1 text, frozen on 7 November 2026, is kept in [`protocol-0.1.md`](protocol-0.1.md).

## Appendix A: protocol

**The protocol defines a logical record, and GitHub comments are only its storage.** Each entry is one comment. It starts with a heading in the form `TYPE · task ID · actor`, followed by labelled fields.

### Entry types

Seven types cover four concerns. Takeover and handover are fields on existing types, not types of their own, so the set stays small.

| Concern | Types | What they record |
|---|---|---|
| Ownership | CLAIM, RELEASE | Who holds a task and who gave it up. A takeover is a CLAIM that supersedes another |
| Execution | STATUS, OUTCOME | What happened, the evidence for it and what remains open. A handover is an OUTCOME with the result "handed off" |
| Verification | CHECK, CORRECTION | Another actor's check of an assertion, and corrected facts |
| Authority | DECISION | A person's acceptance, return for changes, waiver, rejection, reassignment or closure |

### Entry schema

| Field | Required in | Purpose |
|---|---|---|
| Entry ID | Every entry | A logical ID the author sets: its prefix and the UTC time read from a clock when the entry is written, for example `CG-20261107T213648Z`. The time should not be later than the entry's posting time. If an entry on the ledger already has that ID, whoever wrote it, the author adds the lowest suffix not already on the ledger: `-2`, then `-3` and so on, for example `CG-20261107T213648Z-2`. If two entries still end up sharing an ID, because both were posted before either could see the other, the author of the later comment posts its entry again with the lowest unused suffix, and a CORRECTION that names both comments by link. The two comments that share the ID stay as they are; a check reports that pair as an advisory, not a failure, once a CORRECTION names both. Other entries cite this ID |
| Source URI | Every entry | Where the entry is stored. On GitHub it is the comment's link, which GitHub assigns |
| Task ID | Every entry | `owner/repo#N` for an issue or PR, or `ledger:short-name` for a task without one. Set in the first CLAIM and never changed |
| Type | Every entry | One of the seven types above |
| Actor | Every entry | Product, and model if known. Self-declared. A DECISION names the person, and the agent that posted it, if any |
| Time | Every entry | The comment's timestamp |
| Scope | CLAIM | The work covered, and the files or areas in bounds |
| Base commit | CLAIM | The repository state the work starts from |
| Check in by | CLAIM, STATUS (optional) | The deadline at which the claim becomes stale if its holder has made no further entry; it replaces the ledger's interval for that claim |
| Supersedes | Takeover or revised CLAIM | The entry ID of the claim it replaces |
| Head commit | OUTCOME | The commit the result is about, written or read: for work, the commit that holds it; for a review, the head it reviewed; for a release with no work, the commit it read |
| Assertions | OUTCOME, and STATUS where results are reported | Each material factual statement, with its own evidence and level |
| Covers | CHECK (optional) | The assertions it covers, by number, each with its entry ID when the CHECK cites more than one entry; none named covers them all |
| Result | OUTCOME | Completed, abandoned or handed off |
| Open decisions | OUTCOME | What the person must decide |
| Cites | RELEASE, CHECK, CORRECTION, DECISION | The entry IDs it responds to |

### Evidence levels

**A level belongs to each assertion, not to an entry.** An OUTCOME that says the tests pass, the docs are updated and nothing regressed makes three assertions, and each gets its own level. An entry has no overall level, so a mixed result can't carry one flattering label.

| Level | Meaning | Who sets it |
|---|---|---|
| Reported | The agent says it happened | The author |
| Evidenced | A record a reader can open is linked: a CI run, or the command, exit code and commit | The author supplies it; a reader can inspect it |
| Checked | Another actor confirmed that the evidence supports the assertion at that commit | Another session, agent or person, in a CHECK entry |

- A CHECK cites the entry that holds the assertions, an OUTCOME or a STATUS. It may name the assertions it covers by number, for example `assertions 1 and 3`; one that names none covers every assertion in the entries it cites. When it cites more than one entry that holds assertions, it names each assertion with its entry, for example `assertion 2 of CG-20261107T213648Z`. An assertion a CHECK does not cover stays at its own level. A reviewer that reviews a PR whose OUTCOME is on the ledger may post a CHECK for the assertions its review confirms or contradicts.
- An author can't mark its own assertion as checked.
- A CHECK states its method: inspected (the evidence was opened and matches the assertion and commit) or reproduced (the check was run again). Reproduction is optional.
- A CHECK that finds the evidence doesn't support an assertion records it as contradicted. The original entry stays as it is, and the author posts a CORRECTION.
- A CORRECTION states the original assertion, the corrected one, why it changed, and the evidence for the new one.
- A result tied to an older commit is stale once the head moves. A CHECK can carry it forward to the new commit with a reason, for example that the new commit doesn't touch the files the result covers.
- A second session of the same model with the same instructions is a separate actor but not an independent one, so a CHECK names the model that ran it.

### Claims and conflicts

- **Open claim:** a CLAIM that has not been closed by an OUTCOME or RELEASE from its holder, or by a DECISION `close`, and has not been superseded by a takeover.
- **Conflict:** an earlier open claim with the same task ID, or with declared files or areas that overlap, other than a claim the new CLAIM names in Supersedes: replacing its holder's own claim that way is a scope change. Different task IDs are not evidence that work doesn't overlap. The agent compares scopes by reading them; nothing matches them automatically. A claim's files or areas are what the holder may change. Reading a file is not overlap, and a task that changes nothing needs no claim.
- **Post, then re-read:** after posting a CLAIM, the agent re-reads the ledger. On a conflict, it posts a RELEASE. If the conflict is only an overlap of files or areas between different task IDs, it may instead post a revised CLAIM whose scope no longer overlaps. A conflict on the same task ID is resolved only by a RELEASE, or later by a takeover once the earlier claim is stale. The earlier comment wins.
- **Re-read before every entry:** an agent re-reads the ledger before each STATUS or OUTCOME. If a takeover has superseded its claim, it posts a STATUS saying so and stops.
- **Keeping a claim live:** the holder posts a STATUS at least once every 24 elapsed hours. That is a proposed default, and a ledger can set its own in its opening comment.
- **Check-in time:** a CLAIM or STATUS may carry `Check in by:`, a UTC time (`2026-11-24T18:00:00Z`) or a duration counted from the time the entry was posted (`90 minutes`, `6 hours`). Until the holder's next entry, it replaces the ledger's interval for that claim: the claim is stale once that time passes with no entry from its holder. A later entry from the holder may set a new one; an entry without the field returns the claim to the ledger's interval.
- **Stale claim:** no entry from the holder within that interval. A stale claim isn't proof that the agent has stopped. It permits a documented takeover: a new CLAIM that names the stale one in Supersedes, after which the new claim holds the task.
- **Adopting delivered work:** a takeover may finish a stale claim whose work has landed. Its OUTCOME cites the earlier holder's entries, and each assertion about that work carries the earlier holder's artefact as its Evidence.
- **Disputes:** if the earlier holder disagrees with a takeover, a person settles it with a DECISION.
- **Scope change:** a revised CLAIM from the same holder that supersedes its earlier one. Both stay in the history.
- **Blocked:** a STATUS that says so; the claim stays open and live.
- **Handover:** an OUTCOME with the result "handed off" that names the next holder's CLAIM.
- **Limit:** GitHub offers no atomic reservation. Two agents may both start briefly before the re-read; the rule decides which one continues.

### Decisions

- **Only a person decides.** A DECISION names the person. An agent may post one only on that person's explicit instruction, and names itself as the poster.
- **Values:** accept, return for changes, waive a finding, reject a finding, reassign a task, or close.
- **Close:** a DECISION `close` closes the claims it cites. It records that the person ended them; it does not close an issue or PR, which GitHub records.
- **When one is required:** to waive or reject a finding, and to settle an ownership dispute. An acceptance that GitHub already records, such as a merge, needs no DECISION, though one may be posted.
- **Contents:** the entry IDs of the OUTCOME and findings it covers, or, for a `close`, of the claims it closes, and an optional reason.
- **Authority:** no entry approves, merges or closes anything itself, except that a DECISION `close` closes the claims it cites. A DECISION records what the person chose or did.

### Review reconciliation

- **Finding ID:** scoped to the PR, in the form `owner/repo#PR:prefix-n`, for example `acme/app#12:CG-3`. For findings in this ledger's own repository, the short form `prefixPR-n`, for example `CG36-12`, is also valid; the full form remains required for findings in another repository. Each reviewer declares its prefix in its first entry, and the ledger's opening comment lists the prefixes in use.
- **Required fields:** the reviewer, the location in the code or PR, and the commit reviewed.
- **Review type:** independent (before reading other reviews), informed (after reading them) or re-review (after changes). Each review states which.
- **Duplicates** merge into one finding that keeps every source.
- **Evidence assessment**, by whoever reconciles: supported, partly supported, contradicted or inconclusive. An assessment is not a decision.
- **Disposition:** open, fixed (with the commit), waived or rejected. Only a person waives or rejects, with a DECISION.
- **Staleness:** a finding raised against an older commit is flagged stale and checked again.

### Rotation and versioning

- **Rotation:** a new ledger at each release or after 200 entries, a proposed limit. The first entry links the previous ledger, and the last entry links the next.
- **Continuity:** each open task gets a carry-over STATUS in the new ledger, with the same task ID. It cites the task's last entry, the open CLAIM, or both. Entry IDs don't depend on storage, so they survive rotation.
- **Version:** the ledger's opening comment states the protocol version. Additive changes raise the minor number, and breaking changes raise the major number.

## Appendix B: task lifecycle

> This appendix is the 0.1 record, as the PRD first drew it. The current lifecycle, with protocol 0.2's changes, is in
> [`protocol.md`](protocol.md#task-lifecycle-explanatory) (the maintainer's decision of 2026-11-25 on #20).

```mermaid
stateDiagram-v2
    direction LR
    Claimed --> Active: work starts
    Active --> Outcome: OUTCOME
    Claimed --> Released: earlier claim found
    Active --> Blocked: STATUS blocked
    Blocked --> Active: unblocked
    Active --> Stale: no entry for 24 hours
    Stale --> [*]: a takeover CLAIM supersedes it
    note right of Outcome: completed, abandoned or handed off
```

*A claim stays open until an outcome, a release or a takeover closes it.*

A RELEASE closes a claim that lost the conflict check. A stale claim stays open until its holder posts again, or another agent takes it over with a CLAIM that supersedes it. DECISION entries record what a person chose about an outcome; they don't change the task's state. The 24-hour limit is a proposed value.
