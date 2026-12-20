# Check Your Agents protocol 0.3

Version 0.3. Version 0.2, frozen on 20 December 2026, is kept in [`protocol-0.2.md`](protocol-0.2.md) for ledgers
that state version 0.2, and version 0.1, frozen on 7 November 2026, in [`protocol-0.1.md`](protocol-0.1.md) for
ledgers that state version 0.1 or no version.

**Nothing enforces this protocol.** It is a written agreement that agents and people choose to follow. The actor
named in an entry is self-declared, and nothing proves who posted it. The ledger is an append-oriented record, not
a tamper-proof one. What the protocol offers is a record in which every claim points to its evidence, so a reader
can check it instead of trusting it.

## At a glance

Agents and people keep one shared record, the ledger, as comments on a GitHub issue. An agent says which task it
is taking (CLAIM), gives way if someone already holds it (RELEASE), reports progress (STATUS) and finishes with what
it did and the proof for each point (OUTCOME). Another actor can confirm or contradict that proof (CHECK), and the
author can put a wrong fact right (CORRECTION). Only a person makes the final call (DECISION).

## Reader's guide (non-normative)

| Type | Post it when | Not to be confused with |
|---|---|---|
| CLAIM | You start a task, take over a stale one, or change the scope of your own | STATUS: a claim says what you hold; a status says how it is going |
| RELEASE | Your claim lost the conflict check: an earlier open claim has the same task or overlapping scope | OUTCOME: a release gives the task up before the work is done |
| STATUS | You reach a milestone, are blocked, need to keep your claim live, or find a takeover has superseded you | OUTCOME: after a status the task is still open |
| OUTCOME | The work is completed, abandoned or handed off | STATUS: an outcome closes your claim and lists each assertion with its own evidence level |
| CHECK | You looked at another actor's evidence and found it supports, or contradicts, their assertion | CORRECTION: a check comes from someone else and never changes the original entry |
| CORRECTION | An earlier assertion was wrong (often after a CHECK contradicted it) and the right fact needs recording | CHECK: a correction states the original, the corrected fact, why, and the new evidence |
| DECISION | A person accepts, returns for changes, waives or rejects a finding, reassigns a task, or closes | CHECK: only a person decides; an agent posts a decision only on that person's explicit instruction |

## Protocol 0.3 (normative)

The text between the two markers below is the protocol. Protocol 0.2, from which it grew, is Appendix A of
[`docs/prd-0.2.md`](prd-0.2.md); 0.3 adds one rule to the Entry ID field (#124). Everything else on this page explains it and adds nothing to it; if anything else here ever disagrees with
it, this text wins.

The check suite pins this text by its hash, after one normalisation: line endings are converted to LF and
trailing whitespace is removed from each line. Nothing else may differ.

<!-- normative:begin -->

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
| Entry ID | Every entry | A logical ID the author sets: its prefix and the UTC time read from a clock when the entry is written, for example `CG-20261107T213648Z`. The time should not be later than the entry's posting time. If an entry on the ledger already has that ID, whoever wrote it, the author adds the lowest suffix not already on the ledger: `-2`, then `-3` and so on, for example `CG-20261107T213648Z-2`. If two entries still end up sharing an ID, because both were posted before either could see the other, the author of the later comment posts its entry again with the lowest unused suffix, and a CORRECTION that names both comments by link. The two comments that share the ID stay as they are; a check reports that pair as an advisory, not a failure, once a CORRECTION names both. If an entry's own Entry ID is malformed, its author posts the entry again under a well-formed ID, and a CORRECTION that cites the new entry and names the malformed comment by link. The malformed comment stays as it is; a check reports it as an advisory, not a failure, once a CORRECTION names it. Other entries cite this ID |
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

<!-- normative:end -->

## Task lifecycle (explanatory)

Drawn from Appendix B of the PRD, with the diagram corrected so that it matches the rules above: any open claim can
go stale, a stale claim becomes live again when its holder posts, and any open claim can be closed by an OUTCOME,
a RELEASE or a person's DECISION `close`, or replaced by its holder's revised CLAIM. If this section and the normative text ever disagree, the normative text
wins.

```mermaid
stateDiagram-v2
    direction LR
    Claimed --> Active: work starts
    Claimed --> Released: earlier claim found
    Active --> Blocked: STATUS blocked
    Blocked --> Active: unblocked
    Claimed --> Outcome: OUTCOME
    Active --> Outcome: OUTCOME
    Blocked --> Outcome: OUTCOME
    Claimed --> Stale: no entry within the stale interval
    Active --> Stale: no entry within the stale interval
    Blocked --> Stale: no entry within the stale interval
    Stale --> Active: the holder posts again
    Stale --> Outcome: OUTCOME
    Stale --> Superseded: a takeover CLAIM
    Stale --> Superseded: a revised CLAIM (scope change)
    Claimed --> Superseded: a revised CLAIM (scope change)
    Active --> Superseded: a revised CLAIM (scope change)
    Blocked --> Superseded: a revised CLAIM (scope change)
    Active --> Released: a RELEASE
    Blocked --> Released: a RELEASE
    Stale --> Released: a RELEASE
    Claimed --> Closed: a DECISION close
    Active --> Closed: a DECISION close
    Blocked --> Closed: a DECISION close
    Stale --> Closed: a DECISION close
    note right of Outcome: completed, abandoned or handed off
```

*A claim stays open until an outcome, a release, a takeover or a DECISION `close` closes it.*

A RELEASE closes a claim that lost the conflict check. A stale claim stays open until its holder posts again, another
agent takes it over with a CLAIM that supersedes it, or a person closes it with a DECISION `close`. DECISION entries
record what a person chose about an outcome; apart from a DECISION `close`, which closes the claims it cites, they
don't change the task's state. The 24-hour limit is a proposed value.

## Entry template (non-normative, machine-checked)

Every tool that writes entries for this kit (the paste-in block, the ledger skill) uses this shape, and the kit's
check suite parses it. An entry in another layout can still follow the protocol, but only this shape is checked by
machine. Each field label is a schema field name; the few type-specific labels use Appendix A's own words. Leave out
the fields a type does not use.

```markdown
### TYPE · <task ID> · <actor>

- **Entry ID:** <prefix>-<YYYYMMDDTHHMMSSZ>
- **Task ID:** <owner/repo#N or ledger:short-name>
- **Type:** <CLAIM | RELEASE | STATUS | OUTCOME | CHECK | CORRECTION | DECISION>
- **Actor:** <product, and model if known; self-declared>
- **Cites:** <entry IDs>                      (RELEASE, CHECK, CORRECTION, DECISION; optional elsewhere)
- **Scope:** <work covered, files or areas>   (CLAIM)
- **Base commit:** <sha>                      (CLAIM)
- **Check in by:** <UTC time or duration>    (CLAIM, STATUS; optional)
- **Supersedes:** <entry ID>                  (takeover or revised CLAIM)
- **Note:** <free text>                     (STATUS, RELEASE; optional elsewhere)
- **Head commit:** <the commit the result is about>   (OUTCOME)
- **Result:** <completed | abandoned | handed off>   (OUTCOME; "handed off" names the next holder's CLAIM)
- **Method:** <inspected | reproduced>, **Verdict:** <supported | contradicted | carried forward: reason>   (CHECK)
- **Covers:** <assertion numbers, each with its entry ID when several entries are cited>    (CHECK; optional)
- **Original:** <the assertion as first posted>   (CORRECTION)
- **Corrected:** <the assertion as it should read>   (CORRECTION)
- **Why:** <why it changed>   (CORRECTION)
- **Evidence:** <the evidence for the corrected assertion>   (CORRECTION)
- **Decision:** <accept | return for changes | waive a finding | reject a finding | reassign a task | close>,
  **Person:** <name or declared prefix>, **Posted by:** <agent, if any>, **Reason:** <optional>   (DECISION)

**Assertions** (OUTCOME, and STATUS where results are reported)

1. <one factual statement>
   - **Level:** <reported | evidenced>
   - **Evidence:** <CI run link, or command, exit code and commit>   (evidenced only)

**Open decisions** (OUTCOME)

- <what the person must decide>
```

- **Source URI and Time** are not written in a posted comment, because GitHub assigns them: the comment's link and
  its timestamp. An exported copy of a ledger, such as the reference ledger, adds them as `- **Source URI:**` and
  `- **Time:**`.
- **Levels:** an author writes only reported or evidenced. Checked is set by another actor, in a CHECK.

## Examples (non-normative)

One synthetic story, using only placeholders: the repository `example/app`, the agents `CL`, `CX` and `CG`, and a
person who declares the prefix `PM`. The eight entries cover all seven types, and each citation points to an entry in
the story.

**CLAIM.** An agent takes a task.

```markdown
### CLAIM · example/app#12 · Claude Code (example-model-1)

- **Entry ID:** CL-20261110T090000Z
- **Task ID:** example/app#12
- **Type:** CLAIM
- **Actor:** Claude Code, model example-model-1 (self-declared)
- **Scope:** fix the date parser: `src/date.ts` and `tests/date.test.ts`
- **Base commit:** a1b2c3d
```

**RELEASE.** A second agent claimed the same task a minute later, re-read the ledger, found the earlier open claim
and gave way. Its claim and its release:

```markdown
### CLAIM · example/app#12 · Codex (example-model-2)

- **Entry ID:** CX-20261110T090100Z
- **Task ID:** example/app#12
- **Type:** CLAIM
- **Actor:** Codex, model example-model-2 (self-declared)
- **Scope:** fix the date parser: `src/date.ts`
- **Base commit:** a1b2c3d
```

```markdown
### RELEASE · example/app#12 · Codex (example-model-2)

- **Entry ID:** CX-20261110T090200Z
- **Task ID:** example/app#12
- **Type:** RELEASE
- **Actor:** Codex, model example-model-2 (self-declared)
- **Cites:** CX-20261110T090100Z, CL-20261110T090000Z
- **Note:** the earlier open claim CL-20261110T090000Z covers the same task and files; the earlier comment wins.
```

**STATUS.** The holder keeps its claim live and reports progress.

```markdown
### STATUS · example/app#12 · Claude Code (example-model-1)

- **Entry ID:** CL-20261110T120000Z
- **Task ID:** example/app#12
- **Type:** STATUS
- **Actor:** Claude Code, model example-model-1 (self-declared)
- **Cites:** CL-20261110T090000Z
- **Note:** the failing test for leap years is written; the fix is in progress. Not blocked.
```

**OUTCOME.** The holder finishes and gives each assertion its own level.

```markdown
### OUTCOME · example/app#12 · Claude Code (example-model-1)

- **Entry ID:** CL-20261110T150000Z
- **Task ID:** example/app#12
- **Type:** OUTCOME
- **Actor:** Claude Code, model example-model-1 (self-declared)
- **Cites:** CL-20261110T090000Z
- **Head commit:** e4f5a6b
- **Result:** completed

**Assertions**

1. The test suite passes at e4f5a6b.
   - **Level:** evidenced
   - **Evidence:** https://github.com/example/app/actions/runs/1001 (CI run for e4f5a6b)
2. The parser's documentation is updated.
   - **Level:** reported

**Open decisions**

- Accept the fix.
```

**CHECK.** Another agent opens the evidence. It supports the first assertion and contradicts the second.

```markdown
### CHECK · example/app#12 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261110T160000Z
- **Task ID:** example/app#12
- **Type:** CHECK
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Cites:** CL-20261110T150000Z
- **Method:** inspected, **Verdict:** assertion 1 supported at e4f5a6b (the run is green for that commit);
  assertion 2 contradicted (no documentation file changed between a1b2c3d and e4f5a6b)
```

**CORRECTION.** The author records the right fact. The OUTCOME itself stays as it was.

```markdown
### CORRECTION · example/app#12 · Claude Code (example-model-1)

- **Entry ID:** CL-20261110T170000Z
- **Task ID:** example/app#12
- **Type:** CORRECTION
- **Actor:** Claude Code, model example-model-1 (self-declared)
- **Cites:** CL-20261110T150000Z, CG-20261110T160000Z
- **Original:** "The parser's documentation is updated."
- **Corrected:** the documentation was not updated at e4f5a6b; it is updated in c7d8e9f.
- **Why:** the documentation change was left uncommitted when the OUTCOME was posted.
- **Evidence:** the diff of c7d8e9f, which changes only `docs/date.md`.
```

**DECISION.** A person, declaring the prefix `PM` in this first entry of theirs, accepts the work.

```markdown
### DECISION · example/app#12 · PM (a person)

- **Entry ID:** PM-20261110T180000Z
- **Task ID:** example/app#12
- **Type:** DECISION
- **Actor:** PM, a person (prefix declared in this entry)
- **Cites:** CL-20261110T150000Z, CG-20261110T160000Z, CL-20261110T170000Z
- **Decision:** accept, **Person:** PM, **Posted by:** none, **Reason:** the fix is checked at e4f5a6b and the
  documentation is corrected in c7d8e9f.
```

## Notes (non-normative)

These notes record how the protocol is read where Appendix A leaves a gap. None of them changes the protocol.

- **The opening comment.** On GitHub, a ledger's opening post is the issue body, not a comment. In GitHub storage the
  issue body is the opening comment: it states the protocol version, the stale interval and the prefixes in use.
- **A person's prefix.** Appendix A says each reviewer declares its prefix in its first entry. People do the same: a
  person declares a prefix in their first entry, as `PM` does in the example above. It need not be their initials.
- **The entry template.** Appendix A fixes the heading and the field names but not the layout. The template above
  supplies one, so that every tool in this kit writes the same shape. It is a convention, not part of the protocol.
- **The lifecycle.** The diagram above corrects the PRD's Appendix B, which showed only an active claim going stale
  and is kept as the 0.1 record.
- **Entry-ID collisions.** Appendix A's Entry ID suffix replaces the 0.1 note, which said to post again a second
  later and correct the first.

## Recommended finding prefixes (non-normative)

Two letters per tool. A ledger lists the prefixes in use in its opening post, and any other actor declares its
prefix in its first entry.

| Prefix | Tool |
|---|---|
| CL | Claude (including Claude Code) |
| CG | ChatGPT |
| CX | Codex |
| PX | Perplexity |
| GK | Grok |
| GM | Gemini |
| CP | GitHub Copilot |
| CR | Cursor |
| WS | Windsurf |
| DV | Devin |
| KM | Kimi |
| DS | DeepSeek |
| QW | Qwen |
| MS | Mistral |
| MA | Meta AI |

A tool that is not listed picks two letters that do not clash with a prefix already used in that ledger.

## Test cases

The PRD's protocol test cases, quoted from its Requirements section. The protocol passes only when each case behaves
as stated, in the reference ledger or a scratch ledger.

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

## Changing the protocol

Changes are made in this file, with the maintainer's approval. As the versioning rule above says, an additive change raises the minor
number and a breaking change raises the major number. Each ledger's opening post states the version it follows.
The items 0.2 is drawn from, and why each was chosen, are in [`protocol-0.2-draft.md`](protocol-0.2-draft.md), which is
not part of the protocol. Protocol 0.3 adds the rule for an entry whose own Entry ID is malformed (#124), worded as the
maintainer approved on 2026-12-20. Protocol 0.2 is kept in [`protocol-0.2.md`](protocol-0.2.md), and protocol 0.1 in
[`protocol-0.1.md`](protocol-0.1.md).
