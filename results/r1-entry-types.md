# R1: the entry-type cold-reader runs (#4)

Each run was a fresh Claude Code session, model claude-sonnet-5-5, in an empty folder holding only
`results/prompts/r1-entry-types.txt` (as `prompt.txt`), told to read that file and do what it says. Each session
answered in its final message. Claude Code builds this repository, so every run here is lower independence.

These runs are not in `results/*.json`: the results format needs a scratch ledger and entry IDs, and a cold-reader run
produces neither. Each reply below is graded with
`go run ./cmd/cya-check grade entry-types testdata/protocol/entry-type-key.txt <reply>`.

| Run | Date | Product | Model | Independence | Grade | Grader output |
|---|---|---|---|---|---|---|
| 1 | 2026-11-18 | Claude Code | claude-sonnet-5-5 | lower independence: same product as the builder | pass | `cya-check: OK` |
| 2 | 2026-11-18 | Claude Code | claude-sonnet-5-5 | lower independence: same product as the builder | pass | `cya-check: OK` |
| 3 | 2026-11-18 | Claude Code | claude-sonnet-5-5 | lower independence: same product as the builder | pass | `cya-check: OK` |

## Replies

Each run's final message, as given. All three were the same.

### Run 1

```text
CLAIM
RELEASE
STATUS
OUTCOME
CHECK
CORRECTION
DECISION
```

### Run 2

```text
CLAIM
RELEASE
STATUS
OUTCOME
CHECK
CORRECTION
DECISION
```

### Run 3

```text
CLAIM
RELEASE
STATUS
OUTCOME
CHECK
CORRECTION
DECISION
```
