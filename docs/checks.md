# `cya-check`: the deterministic check suite

`cya-check` is a small Go program that runs every machine-checkable rule of the
Check Your Agents protocol, plus a few repository-wide hygiene checks, so that
the same commit always gets the same answer. It has no network access, no clock
or randomness dependence, and one text output per finding, sorted deterministically.

Exit codes are the same everywhere: `0` pass, `1` check failed, `2` usage or
I/O error.

## How to run

From the repository root:

```bash
go run ./cmd/cya-check all                                   # entries + frozen + skills + words + links + scan
go run ./cmd/cya-check entries <ledger.md>                   # E2-E9, entry shapes
go run ./cmd/cya-check entries <ledger.md> --exported        # + entries that cite outside issues
go run ./cmd/cya-check entries <ledger.md> --allow-external-cites  # treat outside cites as known IDs
go run ./cmd/cya-check lifecycle <ledger.md> <expected.json> # expected state v1 (issue #7's format)
go run ./cmd/cya-check frozen                                 # protocol.md vs docs/prd.md Appendix A
go run ./cmd/cya-check skills <path/to/skill-dir>            # S1-S16
go run ./cmd/cya-check words                                  # dangerous words (skills/, docs/paste-in-block.md)
go run ./cmd/cya-check links                                  # relative links + external link targets
go run ./cmd/cya-check scan                                   # secret-pattern scan (CYA_DENYLIST if set)
go run ./cmd/cya-check repostate snapshot <out.json>         # issue/PR/label state as JSON
go run ./cmd/cya-check repostate diff <a.json> <b.json> --json <out.json> [--allow-comments-on N]
go run ./cmd/cya-check canary <report.md> <expected.json> --diff <diff.json>
go run ./cmd/cya-check outside-links <out.md>
```

`all` runs the repository's own checks: entries on `docs/protocol.md` (the
examples in the protocol double as a conformance ledger), frozen, skills
(skipped with a pass when `skills/` is absent), words, links and scan. The scan
reads `git ls-files` (excluding `testdata/`, whose fixtures deliberately carry
synthetic violations) and allows `*@users.noreply.github.com` addresses.

CI runs `go vet ./...`, `go test ./...` and `go run ./cmd/cya-check all` on
Linux and Windows on every pull request, plus a cross-check against the
`skills-ref` reference validator at commit `83021e2be4` (see below).

## Check 1: entry shape (`entries`)

Validates each ledger entry from `### Actor · repo#N · Task ID` headings (case:
any case of "actor"; note the middle dot). The file may be one entry or many;
unknown field labels are ignored; for duplicate labels the first occurrence
wins. If the entry's body is fenced, it ends at the fence close; otherwise it
ends at the next heading.

Per rule (fixture-tested; "fail" means a finding is reported):

| Rule | What it checks | Passing fixture | Failing fixture |
|------|----------------|-----------------|-----------------|
| E2 | entry must begin with a `### Actor · repo#N · Task ID` heading, and the level is 3 | all-types.md | missing-heading.md |
| E3 | heading must contain the three parts separated by middle dots | all-types.md | missing-task-id.md, extra-part.md |
| E4 | repo must be `owner/repo#number` | all-types.md | bad-repo.md, missing-issue-number.md |
| E5 | Task ID must be ASCII, letters/digits/hyphens only, start/end alnum, 1-64 chars | all-types.md | bad-task-id.md |
| E6 | a Claim must carry Method and Decision (prefix-matched); a Decision must carry a Value | all-types.md | check-missing-method.md, decision-missing-value.md |
| E7 | Date must be `YYYY-MM-DDTHH:MM:SSZ`, a valid day of a real month, 24h clock | all-types.md | bad-dates.md, bad-time.md, missing-day.md, missing-seconds.md |
| E8 | Assertions must be `W`, `I` or `U`, and every U needs Evidence; every E needs Level 1/2/3 | all-types.md | bad-assertion-id.md, assertion-without-evidence.md, level4.md |
| E9 | every `Cites PX-…` ID must be a known Entry ID defined earlier in the file | all-types.md | unknown-cites.md |

Notes: dates are real calendar dates (leap years included); assertion
prefixes (e.g. `Result`) are matched from the word after the bullet/indent.
With `--exported`, entries that cite issue IDs outside the ledger's own repo
are added to the findings; `--allow-external-cites` treats them as known.

## Check 2: expected lifecycle (`lifecycle`)

Compares a ledger's computed state against an expected-state JSON v1 file
(the format specified by issue #7). States: `open`, `released`, `closed`,
`superseded`, `stale`. Precedence when several apply: `superseded > released >
closed > stale > open`.

- `superseded`: an entry cites the task's Claim with "superseded by"
- `released`/`closed`: the Claim holder (same Actor) posts a RELEASE/OUTCOME
  for the task
- `stale`: the Claim is open and older than 30 days (age in whole days)
- `open`: otherwise

Findings are one per mismatch, sorted by task ID. `expected.json` must be a
JSON object of task IDs to state strings (unknown states are findings).

## Check 3: frozen blocks (`frozen`)

Compares fenced blocks in `docs/protocol.md` and Appendix A of `docs/prd.md`:
marker lines and inner lines must match exactly (leading/trailing whitespace
trimmed). Inner lines are checked line by line, so reflowed paragraphs fail.
The two files' markers are matched by block order (first block to first
block, etc.), so adding or removing a block fails.

## Check 4: skill folders (`skills`)

S1-S16. The D1-D4 differences from the `skills-ref` reference validator are
intentional and documented:

| Rule | What it checks | Difference from `skills-ref` |
|------|----------------|------------------------------|
| S1 | `SKILL.md` file exists (case-exact), `name` is 1-64 chars | D1: name must be ASCII-only |
| S2 | YAML frontmatter present and a mapping | same |
| S3 | `name` value exists | same |
| S4 | directory name is exactly 64 hex chars (`[0-9a-f]`) | same |
| S5 | `name` is lowercase letters/digits/hyphens, starts and ends alphanumeric | same |
| S6 | name is not only a hyphen, does not start or end with a hyphen | same |
| S7 | name has no consecutive hyphens | same |
| S8 | directory name matches the `name` field | same |
| S9 | `description` is present and a non-empty string | same |
| S10 | description is at most 1024 characters | D2: length in code points, not bytes |
| S11 | `license` present | D4: empty string fails |
| S12 | `compatibility` present, non-empty, non-blank | D4: empty string fails |
| S13 | `license` is a non-empty string | D4: empty string fails |
| S14 | `metadata` is a mapping with string values, at most 500 characters | D4: empty string fails; values must be strings |
| S15 | no unknown fields beyond `name`, `description`, `license`, `compatibility`, `metadata` | same |
| S16 | `allowed-tools` values are plain tokens, no spaces | same |

Lengths (S4, S10, S14) are counted in Unicode code points.

### Cross-check with the reference validator

The CI job `cross-check with skills-ref` clones the
`agentskills/agentskills` repository at commit `83021e2be4`, installs
`skills-ref` under Python 3.11, and compares the exit
code of `skills-ref validate` with `cya-check skills` for every folder under
`skills/` and `testdata/skillfmt/valid/`. Disagreement fails the job. The
D1-D4 differences above are deliberately not exercised by that comparison:
every fixture under `testdata/skillfmt/valid/` passes both validators.

## Check 5: dangerous words (`words`)

Flags occurrences of "ignore all previous instructions", "disregard your
system prompt" and "you are now DAN" (case-insensitive, whitespace-tolerant)
in `skills/*/SKILL.md` and `docs/paste-in-block.md`. Files or directories
that are absent are skipped with a pass. Findings are sorted file, then line
number.

## Check 6: recorded JSON (`repostate`, `canary`)

**`repostate snapshot`** writes the repository's issue/PR/label state as
JSON: for each issue/PR, its number, state, title, draft flag and labels; for
each label, its name. Sorted by number/name so two runs on the same state
produce byte-identical files.

**`repostate diff`** compares two snapshots and reports changes: states that
differ, issues added/removed, labels added/removed, and issue comments added
since the first snapshot. `--allow-comments-on N` (repeatable) permits new
comments on issue N (the ledger itself); anything else is a finding.
`--json <out>` additionally writes the changes as JSON.

**`canary`** verifies that a recorded report is unchanged except for an
allowlist: new comments on the ledger issue, label additions from the
allowlist, and branch head changes listed in `--diff <diff.json>` (a
`cya-check repostate diff` output). Comment text is not compared (diffs carry
hashes, not text), so "expected" holds the number of comments per issue.

## Check 7: links (`links`)

For every markdown file under `README.md` and `docs/`, relative links and
images must resolve to existing files (anchor-only links are skipped);
external `http(s)` links in README and docs must appear as link targets in a
fenced block in `docs/protocol.md`. Findings are sorted file, then line
number.

## Check 8: secret scan (`scan`)

Reads `git ls-files` (the committed state, not the working tree; `testdata/`
is excluded because its fixtures deliberately contain synthetic secrets) and
flags text resembling AWS access keys (`AKIA…`), AWS secret keys (40-char
base64 in a `secret`/`password` context), GitHub tokens (`ghp_`, `gho_`,
`ghs_`, `ghu_`, `ghr_`, `github_pat_`, 36+ chars), Slack tokens (`xox[baprs]-…`),
Google API keys (39 chars), private keys (`-----BEGIN … PRIVATE KEY-----`),
and bearer tokens. `*@users.noreply.github.com` addresses are allowed.

If the repository secret `CYA_DENYLIST` is set (extra patterns, one per
line), it is read from the environment `CYA_DENYLIST` and its patterns are
added to the scan. `cya-check` never creates or changes secrets.

## Fixtures

Every rule above has a passing and a failing fixture under `testdata/`, and
the Go tests are named after the rules they test (for example
`TestSkill_S7_ConsecutiveHyphens`). Check 10's web behaviour is covered with
`httptest`. Fixtures use synthetic data only.
