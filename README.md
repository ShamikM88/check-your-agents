# Check Your Agents

**Check Your Agents is an open-source accountability protocol for multi-agent work.**

> Your agent says it's done. Here's how to check.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo/cya-logo-dark.png">
    <img src="assets/logo/cya-logo-light.png" alt="Check Your Agents logo: the letters CYA, with the A ending in a green check mark" width="480">
  </picture>
</p>

It is a lightweight, tool-independent record of what AI agents were asked to do, what they report doing, the evidence
behind those reports, and what remains for a person to decide.

## What it does

Each claim an agent makes is marked with how well it is backed: reported, evidenced, or independently checked, one mark per assertion. What remains for a person to decide is recorded as a decision by that person, not left implied. It is plain text on a GitHub issue, so it works across tools: an agent that can read and write text can keep it, and you can read it without installing anything.

**Status: v0.2.0 is released, under protocol 0.2.** The core is the protocol, a paste-in block, a reference ledger, a
ledger skill and a compatibility guide, with two read-only companion skills. Codex on Windows passed its last three graded runs (2026-12-06), after the skill was told to copy comment links from GitHub ([#87](../../issues/87)). Earlier runs had linked evidence that does not exist, which now fails ([#109](../../issues/109)); 7 of its 18 graded runs have passed overall. The agent-prompt and decision-brief skills are drafts for 0.3 ([#95](../../issues/95), [#75](../../issues/75)); in its graded runs, decision-brief passed 3 of 3 in Codex and 2 of 3 in Claude Code ([C3](results/c3-decision-brief.md)); agent-prompt passed none of its first graded runs in either tool, because each run shortened the fixed guardrails, and 2 of 3 in Claude Code once it printed them with a script ([C4](results/c4-agent-prompt.md)).

## Where to look

- [Getting started](docs/getting-started.md): a first valid claim with nothing to install. A timed run by a fresh agent posted its first valid claim in under a minute ([#10](../../issues/10)).
- [Security and permissions](docs/security.md): checking is read-only by default, and the only write is a documented
  ledger entry.
- [All pages](docs/README.md): an index of everything in `docs/`.
- [Product requirements](docs/prd.md): the plan for 0.3. [The PRD for 0.1 and 0.2](docs/prd-0.2.md), frozen, holds
  who the product is for, the evidence behind it, and the protocol (Appendix A, now protocol 0.2).
- [Protocol 0.2](docs/protocol.md): the rules agents follow, with a reader's guide, a template and examples.
  [Protocol 0.1](docs/protocol-0.1.md) is kept for ledgers that state 0.1 or no version.
- [Build plan](docs/build-plan.md): what 0.1 delivers, in what order, and how each piece is checked.
- [Reference ledger](docs/reference-ledger.md): a worked, synthetic ledger on real GitHub comments. It shows every protocol
  test case except the planted instruction, which the ledger skill's agent runs test.
- [The agent-ledger skill](docs/skills/agent-ledger.md): a skill that keeps the ledger for tools that load skills, such
  as Claude Code. Codex uses the same skill format, but no Codex run was made for 0.1.
- [The collect-reviews skill](docs/skills/collect-reviews.md): a read-only companion that gathers every review of a pull
  request into one checked findings table, and leaves every decision to a person.
- [The verify-claims skill](docs/skills/verify-claims.md): a read-only companion that checks each factual claim in a
  document, pull request description or OUTCOME entry against the repository, with a verdict and the check behind it.
- [The agent-prompt skill](docs/skills/agent-prompt.md): a draft for 0.3. A read-only companion that writes a complete,
  self-contained prompt for another agent, with the live repository state and the full guardrails.
- [The decision-brief skill](docs/skills/decision-brief.md): a draft for 0.3. A read-only companion that explains each open
  decision with lettered options, their costs and one recommendation, and leaves the choice to a person.
- [Paste-in block](docs/paste-in-block.md): instructions you paste into any agent so that it keeps the ledger, with
  nothing installed.
- [Releases](https://github.com/ShamikM88/check-your-agents/releases/latest): pushing a `v*` version tag publishes a GitHub Release with the three skills in one zip, built from the tagged commit, and its SHA-256 checksum.
  Unzip it into `.claude/skills/` (Claude Code) or `.agents/skills/` (Codex); each skill's page has the details.
- Claude Code plugin: in a Claude Code session, run `/plugin marketplace add ShamikM88/check-your-agents`, then
  `/plugin install check-your-agents@check-your-agents`, to install the three published skills in one step. The
  draft skills join it when they are published.
- [Compatibility](docs/compatibility.md): which tools were tested at which of the four levels, counted from the graded runs.
- [Comparison](docs/comparison.md): how MAC and Multi-Agent Ledger compare with 0.1, and what each does better.
- [Check suite](docs/checks.md): every check `cya-check` runs, its rules, and how to run it.
- [Agent ledger](../../issues/83): this repository's own ledger, under protocol 0.2. [The first ledger](../../issues/1) was kept while the protocol and its checks were being built, so many of its entries do not pass `cya-check entries` ([#40](../../issues/40)).

## Licence

[MIT](LICENSE).
