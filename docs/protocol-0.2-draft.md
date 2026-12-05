# Protocol 0.2 draft

**This is a proposal, not the protocol.** The protocol is in [`protocol.md`](protocol.md): 0.2, drawn from this page
(#65), with 0.1 kept in [`protocol-0.1.md`](protocol-0.1.md). Nothing on this page changes either. No protocol check in `cya-check` reads this page; the link checks, the data scan and the outside-link
report read it, as they read every page in `docs/`. 0.2 is built while the repository is private, and the launch
ships 0.2 (the maintainer's decision of 2026-11-24 on #20); this page collects what 0.2 changes, so each change is
reviewed before it is made.

Tracked on #20, where the plan for this page was signed off on 2026-11-24, and where the maintainer's decisions on
D2, D3, D6, D7 and D10 were recorded.

## At a glance

Watching agents use 0.1 on this repository's own ledger, and auditing it, found eleven places where the protocol
is unclear, contradicts the check suite, or leaves a common case with no clean ending. Each is an item below:

| Item | What changes | Change | Status |
|---|---|---|---|
| [D1](#d1-a-per-claim-stale-interval) | A claim can set its own check-in time | Additive | Proposed |
| [D2](#d2-ending-a-claim-whose-holder-went-silent) | A silent holder's claim gets a clean ending | Clarifies | Decided: (a) and (c) |
| [D3](#d3-what-decision-close-closes) | DECISION `close` closes the claims it cites | Clarifies | Decided: (i) |
| [D4](#d4-narrowing-does-not-clear-a-same-task-conflict) | Narrowing scope clears only a cross-task overlap | Clarifies | Proposed |
| [D5](#d5-what-a-rotation-carry-over-cites) | A carry-over STATUS may cite the open CLAIM | Additive | Proposed |
| [D6](#d6-an-outcome-with-no-commit) | Head commit is the commit the result is about | Clarifies | Decided: (iii) |
| [D7](#d7-a-route-to-the-checked-level) | A CHECK can name the assertions it covers | Additive | Decided: (a) |
| [D8](#d8-an-entry-id-is-read-from-a-clock) | An Entry ID's time comes from a clock | Clarifies | Proposed |
| [D9](#d9-reading-is-not-overlap) | Reading a file needs no claim | Clarifies | Proposed |
| [D10](#d10-short-finding-ids-and-the-rotation-limit) | Short finding IDs; the rotation limit | Additive | Decided: (i) |
| [D11](#d11-an-entry-id-suffix-for-collisions) | An optional suffix when two Entry IDs collide | Additive | Proposed |

Two kit items for the 0.2 release follow the protocol items: the `decision-brief` companion skill
([K1](#k1-the-decision-brief-companion-skill)) and the version-aware checks ([K2](#k2-what-the-check-suite-needs)).

## How to read an item

Each item gives the problem and its evidence, the 0.1 text it touches (quoted from Appendix A unless it says
otherwise), the proposed 0.2 text, the kind of change, and what the check suite would need. An item that adds a
field also gives the line it adds to the entry template in [`protocol.md`](protocol.md#entry-template-non-normative-machine-checked),
because the template is what agents copy.

- **Additive** changes add an optional field or value; every valid 0.1 entry stays valid. They raise the minor
  number.
- **Clarifies** means the change settles a reading the 0.1 text leaves open, without making a valid 0.1 entry invalid.
  D4 is the closest call; its entry says why.
- **Breaking** would make a valid 0.1 entry invalid and raise the major number. No item proposes one.
- **Decided** items record the maintainer's choice. The options not chosen are kept, marked so, as the record of
  what was weighed.

## D1. A per-claim stale interval

**Problem.** One interval covers every claim on a ledger. A chat reviewer's session lasts minutes; a build can run
overnight. On ledger #1, a reviewer that stopped at 22:04 UTC stayed live for another 24 hours after its work had
landed (#20, item 1). It also answers Q2 in
[`comparison.md`](comparison.md): a stale indicator a checker can read without reading prose.

**0.1 text.** "Keeping a claim live: the holder posts a STATUS at least once every 24 elapsed hours. That is a
proposed default, and a ledger can set its own in its opening comment."

**Proposed 0.2 text.** Add to Claims and conflicts:

> - **Check-in time:** a CLAIM or STATUS may carry `Check in by:`, a UTC time (`2026-11-24T18:00:00Z`) or a
>   duration counted from the time the entry was posted (`90 minutes`, `6 hours`). Until the holder's next entry, it
>   replaces the ledger's interval for that claim: the claim is stale once that time passes with no entry from its
>   holder. A later entry from the holder may set a new one; an entry without the field returns the claim to the
>   ledger's interval.

"Counted from the time the entry was posted" replaces the first draft's "from the entry's own time", on the
maintainer's decision of 2026-11-26 on #72.

Add `Check in by` to the schema table, as optional on CLAIM and STATUS, and add to the entry template, after Base
commit:

```
- **Check in by:** <UTC time or duration>    (CLAIM, STATUS; optional)
```

**Change.** Additive.

**Checks.** `entries`: the field's form, and a time that is not before the entry's own Entry ID time. `lifecycle`
and the live-ledger audit: a per-claim deadline in the stale computation, with a duration counted from the posting
time, or from the Entry ID time when a file has no posting times.

## D2. Ending a claim whose holder went silent

**Decided on 2026-11-24: (a) and (c).** (a) is the normal path when the work needs finishing; (c), through D3 (i),
ends a claim nobody needs to finish. (b) was not chosen.

**Problem.** Only the holder closes its claim, with an OUTCOME or a RELEASE. When a session ends after delivering
its work but before its OUTCOME, the claim stays open and stale until another agent takes it over. 0.1 allows that
takeover, but nothing in the kit performs it, and nothing ends a claim that nobody needs to finish. On ledger #1, a
reviewer posted both its PR reviews and a STATUS listing them, then ran out of session; the maintainer closed the
claim with a DECISION, and `lifecycle` still reads it as stale (#20, item 2).

**0.1 text.** "Open claim: a CLAIM that no OUTCOME or RELEASE from its holder has closed, and no takeover has
superseded." "Stale claim: … It permits a documented takeover: a new CLAIM that names the stale one in Supersedes,
after which the new claim holds the task."

**Options.**

- **(a) Takeover that adopts delivered work. Chosen.** No new rule: 0.1 already allows the takeover once the claim is
  stale. 0.2 adds guidance:

  > - **Adopting delivered work:** a takeover may finish a stale claim whose work has landed. Its OUTCOME cites the
  >   earlier holder's entries, and each assertion about that work carries the earlier holder's artefact as its
  >   Evidence.

  Keeps the record complete without a person. The agent-ledger skill deliberately does not take over stale claims
  in 0.1 (CG19-2, waived on #8), so a later skill version would add the path.
- **(b) A `lapsed` result. Not chosen.** Add a fourth Result, `lapsed`, to OUTCOME:

  > - **Lapsed:** a person, or an agent on a person's explicit instruction, may post an OUTCOME with the result
  >   "lapsed" for a stale claim it does not hold. It cites the claim and what the holder delivered, and names the
  >   person. It closes the claim; it asserts nothing about the work beyond what it cites.

  Covers a claim nobody needs to finish. Needs a new rule that lets a non-holder close a claim.
- **(c) DECISION `close`, through D3 (i). Chosen.** A person's DECISION `close` that cites the stale claim closes it.
  No new result is needed, and only a person can do it, as with every DECISION.

(a) and (b) are not exclusive; (b) and (c) do the same job, so at most one of them was needed. The issue recommended
(a) and (b) together; (c) appeared while writing this draft.

**Change.** Clarifies. (a) is guidance on a takeover 0.1 already allows, and adds no field or value. (c) is D3 (i),
classified there.

**Checks.** (a): none beyond today's takeover rules. (c): see D3.

## D3. What DECISION `close` closes

**Decided on 2026-11-24: (i).** It is the only use of `close` on ledger #1 (2026-11-12, citing a reviewer's CLAIM and
STATUS on #18).

**Problem.** `close` is a DECISION value, but 0.1 does not say what it closes: a claim, a task or an issue. The
lifecycle check maps a DECISION only to finding IDs, and the live-ledger audit reports a `DECISION-CLOSE-NO-EFFECT`
advisory for each one (#20, item 3).

**0.1 text.** "Values: accept, return for changes, waive a finding, reject a finding, reassign a task, or close."
"Authority: no entry approves, merges or closes anything itself. A DECISION records what the person chose or did."
"Open claim: a CLAIM that no OUTCOME or RELEASE from its holder has closed, and no takeover has superseded." Outside
Appendix A, the lifecycle paragraph of [`protocol.md`](protocol.md#task-lifecycle-explanatory) says "DECISION
entries record what a person chose about an outcome; they don't change the task's state."

**Options.**

- **(i) Define `close`. Chosen.** Add to Decisions:

  > - **Close:** a DECISION `close` closes the claims it cites. It records that the person ended them; it does not
  >   close an issue or PR, which GitHub records.

  and amend the two sentences that would contradict it:

  > - **Open claim:** a CLAIM that no OUTCOME or RELEASE from its holder, and no DECISION `close`, has closed, and no
  >   takeover has superseded.
  > - **Authority:** no entry approves, merges or closes anything itself, except that a DECISION `close` closes the
  >   claims it cites. A DECISION records what the person chose or did.

  > - **Contents:** the entry IDs of the OUTCOME and findings it covers, or, for a `close`, of the claims it closes,
  >   and an optional reason.

  The task lifecycle section of `protocol.md`, which is explanatory, changes to match:

  - its introduction: "any open claim can be closed by an OUTCOME, a RELEASE or a person's DECISION `close`, or
    replaced by its holder's revised CLAIM" (0.1's introduction also leaves out the RELEASE);
  - the state diagram: a new state, `Closed`, with an edge from each of Claimed, Active, Blocked and Stale, labelled
    "a DECISION `close`"; and edges from Active, Blocked and Stale to Released, labelled "a RELEASE", since the suite
    already accepts a RELEASE from any open state (0.1's diagram shows one only from Claimed);
  - the summary line: "*A claim stays open until an outcome, a release, a takeover or a DECISION `close` closes it.*";
  - the paragraph after it, second sentence: "A stale claim stays open until its holder posts again, another agent
    takes it over with a CLAIM that supersedes it, or a person closes it with a DECISION `close`.";
  - the same paragraph, third sentence: "DECISION entries record what a person chose about an outcome; apart from a
    DECISION `close`, which closes the claims it cites, they don't change the task's state."

  Appendix B of `prd.md` (now `prd-0.2.md`), which the section was first drawn from, is not edited: it stays as the 0.1 record, and a
  note above it says the current lifecycle is in `protocol.md` (the maintainer's decision of 2026-11-25 on #20: the
  PRD is the document that started the build, and the solution may have evolved through implementation).

  No other meaning of `close` is in use on ledger #1.
- **(ii) Add a value. Not chosen.** Keep `close` as it is and add `close a claim` with the meaning in (i). Leaves the
  existing value as undefined as it is now.

**Change.** Clarifies: (i) adds no field or value, and settles what an existing value means. No valid 0.1 entry
becomes invalid, but a 0.1 DECISION `close` that cites a claim starts to close it when read as 0.2; a ledger states its
version, so a 0.1 ledger is read as before.

**Checks.** `lifecycle` and the audit: a DECISION `close` closes the cited claims, and the
`DECISION-CLOSE-NO-EFFECT` advisory goes for 0.2 ledgers. The amended Open claim, Authority and Contents bullets
change the frozen text's hash, as every 0.2 change does (K2).

## D4. Narrowing does not clear a same-task conflict

**Problem.** A conflict is an earlier open claim with the same task ID, or with overlapping files or areas. The
resolution offered is a RELEASE or "a revised CLAIM whose scope no longer overlaps". Narrowing scope never changes the
task ID, so for a same-task conflict with another holder the revised claim still conflicts (CG18-2, CG19-3;
#20, item 4). Q1 in [`comparison.md`](comparison.md), on
one owner per task, is the same question.

**0.1 text.** "Conflict: an earlier open claim with the same task ID, or with declared files or areas that overlap."
"Post, then re-read: … On a conflict, it posts a RELEASE, or a revised CLAIM whose scope no longer overlaps. The
earlier comment wins." "Scope change: a revised CLAIM from the same holder that supersedes its earlier one."

**Proposed 0.2 text.** Replace the Conflict bullet's first sentence, "Conflict: an earlier open claim with the same
task ID, or with declared files or areas that overlap.", with:

> - **Conflict:** an earlier open claim with the same task ID, or with declared files or areas that overlap, other
>   than a claim the new CLAIM names in Supersedes: replacing its holder's own claim that way is a scope change.

A holder's second CLAIM that does not name its earlier one in Supersedes still conflicts with it, on the same task or
on overlapping files, as in 0.1.

In Post, then re-read, replace the sentence "On a conflict, it posts a RELEASE, or a revised CLAIM whose scope no
longer overlaps." with:

> On a conflict, it posts a RELEASE. If the conflict is only an overlap of files or areas between different task IDs,
> it may instead post a revised CLAIM whose scope no longer overlaps. A conflict on the same task ID is resolved only
> by a RELEASE, or later by a takeover once the earlier claim is stale.

"The earlier comment wins." stays, and the Scope change bullet is unchanged.

**Change.** Clarifies. 0.1's Conflict bullet has no exception, but its Scope change bullet already lets a holder
replace its own claim with a revised CLAIM that supersedes it, so 0.1 cannot mean that replacement is a conflict; the
new Conflict bullet says so, and nothing else changes for a holder's own claims. For any other earlier open claim on
the same task, 0.1's definition already says a narrowed claim still conflicts, so no conforming 0.1 behaviour becomes
invalid; what changes is the instruction an agent reads. If the
review reads it as removing a permitted behaviour, it is breaking, and the choice is between raising the major number
and leaving the wording to 1.0.

**Checks.** The live-ledger audit reports a same-holder narrowed claim with the same task ID as an advisory until this
is decided (the sign-off of 2026-11-20 on #20). Under 0.2 it is a same-task conflict when another holder's earlier
claim is open, and a scope change when it is not.

## D5. What a rotation carry-over cites

**Problem.** 0.1 says the carry-over STATUS carries the entry ID of the task's last entry. The rotation check, written
from #21, expects it to cite the open claim
(#20, comment point 5).

**0.1 text.** "Continuity: each open task gets a carry-over STATUS in the new ledger, with the same task ID and the
entry ID of its last entry."

**Proposed 0.2 text.**

> - **Continuity:** each open task gets a carry-over STATUS in the new ledger, with the same task ID. It cites the
>   task's last entry, the open CLAIM, or both.

**Change.** Additive: 0.1 requires the last entry's ID, so a carry-over that cites only the claim is a new valid form.
A carry-over that cites the last entry, as 0.1 says, stays valid.

**Checks.** The rotation check today requires the claim; it would also accept a carry-over that cites only the task's
last entry. It also requires the carry-over's Actor to equal the claim's (`internal/lifecycle/lifecycle.go`,
`compareRotation`); that rule stays, so a carry-over is posted by the claim's holder, and the check still finds the
carried claim from the expected-state file, not from the citation.

## D6. An OUTCOME with no commit

**Decided on 2026-11-24: (iii)**, an option added at decision time. 10 of the 11 OUTCOMEs on ledger #1 without a Head
commit are completed reviews, which (i) did not cover, and (ii) covered only with a placeholder.

**Problem.** In the real-edit overlap runs of the paste-in block, two agents released correctly and made no branch.
Their OUTCOMEs (abandoned; handed off) had no Head commit, because they wrote none, and the entries check rejected them
(E6). The two runs are recorded as failures in `results/r2-paste-in-block.json`
(#20, comment point 6).

**0.1 text.** Schema: "Head commit | OUTCOME | The commit that holds the reported result".

**Options.**

- **(i) Optional when there is no result. Not chosen.** Head commit is required for `completed`, and optional for
  `abandoned` and `handed off`.
- **(ii) Always present, with `none`. Not chosen.** Head commit stays required; `none` is a valid value when no commit
  holds a result, and the OUTCOME then names the commit it read in a Note.
- **(iii) The commit the result is about. Chosen.** Head commit stays required, and its purpose becomes:

  > The commit the result is about, written or read: for work, the commit that holds it; for a review, the head it
  > reviewed; for a release with no work, the commit it read.

  The entry template's Head commit line becomes:

  ```
  - **Head commit:** <the commit the result is about>   (OUTCOME)
  ```

**Change.** Clarifies: the field stays required in the same form, and its purpose now covers OUTCOMEs that wrote
nothing. Every valid 0.1 OUTCOME stays valid.

**Checks.** None for E6, which already requires the field. The block and the skill: the wording that tells an agent
which commit to give, with a passing fixture for a review OUTCOME and a release with no work.

## D7. A route to the checked level

**Decided on 2026-11-24: (a)**, after round 2 of the review on #63 (PX63-16).

- **(a) Names none, covers all. Chosen.** A CHECK that names no assertions covers every assertion in the entries it
  cites. Today the check suite reads it that way only when the CHECK cites exactly one OUTCOME; 0.2 extends it to
  every OUTCOME and STATUS a CHECK cites.
- **(b) Covers only what it names. Not chosen.** A CHECK that names no assertions covers none. It changes how the
  existing checks read a 0.1 CHECK with a bare verdict.
- **(c) Naming required. Not chosen.** A CHECK must name its assertions when the cited entry has more than one. It
  makes some valid 0.1 CHECKs invalid, which is breaking.

**Problem.** Nothing in the ordinary workflow produces the checked level. The paste-in block leaves CHECK out, the
agent-ledger skill has no step or example for it, and an entry's assertions cannot be told apart by a CHECK that
covers only some of them (audit finding CL-23, listed on #20).

**0.1 text.** "Checked | Another actor confirmed that the evidence supports the assertion at that commit | Another
session, agent or person, in a CHECK entry". Schema: "Assertions | OUTCOME, and STATUS where results are reported".

**Proposed 0.2 text.** Add to Evidence levels:

> - A CHECK cites the entry that holds the assertions, an OUTCOME or a STATUS. It may name the assertions it covers by
>   number, for example `assertions 1 and 3`; one that names none covers every assertion in the entries it cites.
>   When it cites more than one entry that holds assertions, it names each assertion with its entry, for example
>   `assertion 2 of CG-20261107T213648Z`. An assertion a CHECK does not cover stays at its own level. A reviewer that reviews a PR whose OUTCOME is on the
>   ledger may post a CHECK for the assertions its review confirms or contradicts.

Add `Covers` to the schema table, as optional on CHECK ("The assertions it covers, by number, each with its entry ID
when the CHECK cites more than one entry; none named covers them all"), and add to the entry template, after the
CHECK's Method line:

```
- **Covers:** <assertion numbers, each with its entry ID when several entries are cited>    (CHECK; optional)
```

The entry-qualified form, `assertion 2 of <entry ID>`, is the maintainer's decision of 2026-11-25 on #65; the
lifecycle check already reads that form in a CHECK's verdict.

**Change.** Additive: naming is optional, so every valid 0.1 CHECK stays valid. For a CHECK that cites one OUTCOME,
the reading is the one the check suite already uses: a bare `supported` or `contradicted` speaks for every assertion
of that OUTCOME (`docs/checks.md`, the lifecycle check). Today the suite counts only the cited OUTCOMEs: a CHECK that
cites one OUTCOME and also a STATUS is attributed to the OUTCOME alone, and one that cites no OUTCOME, or more than
one, is reported as a verdict it cannot attribute. Under 0.2 every cited OUTCOME and STATUS is covered.

**Checks.** `entries`: the parser learns the `Covers` label, which it does not know today, and the assertion
numbers a CHECK names exist on the cited entry. `lifecycle`: a verdict with no named assertions is attributed to
every assertion of every OUTCOME and STATUS the CHECK cites, under 0.2 only, with fixtures for one cited entry,
several, and a STATUS; `Covers`, when present, limits the verdict to the assertions it names. Kit: the block and the
skill gain a CHECK step (K2).

## D8. An Entry ID is read from a clock

**Problem.** The Entry ID is the citation key, and its time is set by the author. On ledger #1, 44 of 293 entry IDs
were more than five minutes from the comment's time, and 36 were later than it (audit finding CL-24, listed on #20). No check compares an
Entry ID's time with its comment's time today.

**0.1 text.** "Entry ID | Every entry | A logical ID the author sets: its prefix and the UTC time, for example
`CG-20261107T213648Z`. Other entries cite this ID"

**Proposed 0.2 text.** Replace the purpose:

> A logical ID the author sets: its prefix and the UTC time read from a clock when the entry is written, for example
> `CG-20261107T213648Z`. The time should not be later than the entry's posting time. Other entries cite this ID

**Change.** Clarifies: the format is unchanged, and "should not" is guidance, so an Entry ID later than its comment,
as the 36 above are, stays valid.

**Checks.** The live-ledger audit has both times and can report an Entry ID later than its comment, or far from it,
as an advisory.

## D9. Reading is not overlap

**Problem.** The block's overlap tests showed that agents read "overlap" as covering only what they would change: a
read-only task never conflicted with a claim on the file it read
(#20, comment point 2; the test
itself moved to #6). 0.1 does not
say.

**0.1 text.** Scope: "The work covered, and the files or areas in bounds". Conflict: "… with declared files or areas
that overlap."

**Proposed 0.2 text.** Add to the Conflict bullet:

> A claim's files or areas are what the holder may change. Reading a file is not overlap, and a task that changes
> nothing needs no claim.

**Change.** Clarifies.

**Checks.** None.

## D10. Short finding IDs and the rotation limit

**Decided on 2026-11-24: (i).** Ledger #1 holds 2,055 short-form IDs and 17 full-form ones, and the lifecycle check
reads only the full form.

**Problem.** Practice has drifted from Appendix A in two places (audit finding CL-26, listed on #20). Reviewers write
finding IDs as `CG36-12`, not `ShamikM88/check-your-agents#36:CG-12`. And ledger #1 held 710 entries (752 comments)
on 2026-11-24, past the 200-entry rotation limit.

**0.1 text.** "Finding ID: scoped to the PR, in the form `owner/repo#PR:prefix-n`, …". "Rotation: a new ledger at each
release or after 200 entries, a proposed limit. …"

**Options for finding IDs.**

- **(i) Allow the short form. Chosen.** `prefixPR-n` (`CG36-12`) is valid for findings in the ledger's own
  repository; the full form stays required for findings in another repository.
- **(ii) Keep the full form. Not chosen.** Correct practice instead: the kit's skills and prompts write the full form.

**Rotation.** No change proposed: the limit is already a proposed default. Rotating ledger #1 is an action under 0.1,
not a 0.2 change.

**Change.** Additive: (i) adds a valid form, and the full form stays valid.

**Checks.** The finding-ID parser in `lifecycle` accepts the short form.

## D11. An Entry ID suffix for collisions

**Problem.** An Entry ID is a prefix and the time to the second, so two entries with one prefix in the same second
share an ID, even from two sessions or models of one product. A recount on ledger #1 found five duplicated Entry IDs,
where a static scan had found four (the sign-off of 2026-11-20 on #20), and on 2026-11-23 a reviewer posted two CLAIMs
with one ID. The [notes on 0.1](protocol-0.1.md#notes-on-01-non-normative) already say "A later version may add a
suffix."

**Proposed 0.2 text.** Add to the Entry ID purpose:

> If an entry on the ledger already has that ID, whoever wrote it, the author adds the lowest suffix not already on
> the ledger: `-2`, then `-3` and so on, for example `CG-20261107T213648Z-2`. If two entries still end up sharing an
> ID, because both were posted before either could see the other, the author of the later comment posts its entry
> again with the lowest unused suffix, and a CORRECTION that names both comments by link. The two comments that share
> the ID stay as they are; a check reports that pair as an advisory, not a failure, once a CORRECTION names both.

The repair never edits a posted entry (the maintainer's decision of 2026-11-25 on #20, option (c); not chosen: (a)
the later author edits its own comment, and (b) the pair stops being reported once corrected).

The 0.1 note on Entry-ID collisions ("post again a second later and correct the first. A later version may add a
suffix.") is replaced by this rule.

**Change.** Additive: every 0.1 ID stays valid.

**Checks.** None accepts the suffix today. Each place that reads an Entry ID must accept it and compare whole IDs,
never a prefix or substring: E2's entry-ID form; the Cites and Supersedes tokens; the audit's ID form; the rotation
check's citation test, which today asks whether Cites contains the claim's ID as a substring, so `…Z-2` would pass
for `…Z`; and the lifecycle check's assertion-reference and verdict patterns, which accept only the unsuffixed form.
Duplicate detection, which compares the full ID, is unchanged, except that under 0.2 a duplicated pair named by a
CORRECTION is reported as an advisory.

## K1. The `decision-brief` companion skill

Not a protocol change: a kit item for the 0.2 release, added by the maintainer on 2026-11-24 ("so far it looks good.
let's include that in 0.2").

**What it is.** A skill that turns a list of open decisions (review findings that need a ruling, design choices,
scope questions) into a plain-English brief: for each decision, what it means, two to four options with what each
costs, and one recommendation, with anything it could not verify marked. It was drafted as a personal skill on
2026-11-19 and has been used on this repository's review rounds since.

**What adopting it needs**, following #11 for
`collect-reviews`:

- A new issue, a C3 criterion in the PRD's companion table, and the maintainer's sign-off on both.
- `skills/decision-brief/SKILL.md` and `docs/skills/decision-brief.md`, with every personal or project-specific value
  removed, passing the format and `skilldocs` checks.
- **Read-only, as every companion skill is.** The personal version records the maintainer's answers on GitHub after
  they are given. The kit version stops at the brief; recording is left to the person, or to the ledger skill as a
  DECISION posted on the person's explicit instruction.
- An auto-graded run on a synthetic sample in the sandbox, with an answer key: every planted decision appears, every
  planted non-decision (a defect with one obvious fix) does not, each decision has two to four options and one
  recommendation, and nothing changes on GitHub.

## K2. What the check suite needs

Every rule in `cya-check` today is 0.1, and none reads a ledger's version. 0.2 needs, at least:

- **Version detection:** read `Protocol version` from a ledger's opening post, and apply 0.1 or 0.2 rules. A ledger
  that states no version is read as 0.1.
- **Per item:** the checks listed above, each with a failing and a passing fixture.
- **The frozen text:** a new pinned hash for 0.2's Appendix A, with 0.1's kept for 0.1 ledgers.
- **The reference ledger:** a scratch case for a silent holder's claim, ended by a takeover that adopts the work (D2
  (a)) and by a DECISION `close` (D2 (c)).
- **The block and the skill:** re-checked against 0.2, with any wording change going back to the maintainer.

## Not proposed

- Any change to 0.1, Appendix A or the approved V3 block and skill before 0.2 is opened.
- Automatic expiry with no entry in the ledger. Every state change stays visible as an entry.
