# Check Your Agents PRD: 0.3

2026-12-05 · Shamik Mukherjee

> **A snapshot.** This PRD records the plan for 0.3 as it was agreed. Once agreed, it is not updated as the product changes. For the current scope, see the [README](../README.md) and the open issues. The plan for 0.1 and 0.2, with the problem, users and evidence behind the product, is kept in [`prd-0.2.md`](prd-0.2.md).

**0.3 publishes two more companion skills and gives Claude Code users a one-command install.** The protocol does not change: 0.3 runs on protocol 0.2, and [`protocol.md`](protocol.md) is its text. This PRD holds no copy of the protocol.

## Scope

| Item | Issue | What ships |
|---|---|---|
| agent-prompt skill | #95 | Builds a complete, self-contained prompt for another agent, with the live repository state, guardrails and a reporting format. Read-only. |
| decision-brief skill | #75 | Explains each open decision with lettered options, their costs and one recommendation, and leaves the choice to a person. Read-only. |
| Plugin marketplace | #81 | One Claude Code plugin with the published skills, installed with one command. The release zip stays the route for other tools. |

Both skills are already in `skills/` as drafts. They are not in the release zip or the plugin until they pass their release checks.

**Not in 0.3:** the user-facing ledger checker (#97) and shared-document ledgers (#96), which wait for a later release (decided 2026-12-05). No change to the protocol, the paste-in block or the agent-ledger skill's rules, apart from fixes from graded runs such as #87.

## Release checks

All before the 0.3 tag:

| Check | Target |
|---|---|
| agent-prompt graded runs | Passes the test plan on #95, with its tools and pass count set there before the runs start |
| decision-brief graded runs | Passes the test plan on #75, set the same way |
| Plugin install | A fresh Claude Code session installs the plugin from the marketplace and lists every published skill (#81) |
| Published list | The plugin, the release zip and the README name the same skills, checked by `cya-check` |
| Scan | No personal data or credentials found on the 0.3 tree (R6) |

## Value measures

Unchanged from [`prd-0.2.md`](prd-0.2.md). 0.3 adds no new measure.

## Risks

| Risk | Response |
|---|---|
| A skill passes graded runs on one tool and fails on another | Publish it with its compatibility level per tool, as for agent-ledger, rather than holding it back |
| The plugin format changes before the tag | The #81 check runs in CI, and `claude plugin validate` is re-run before tagging |
| A draft ships by accident | The published list is checked against `skills/`, the zip and the plugin on every pull request |
