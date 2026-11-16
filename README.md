# Check Your Agents

**Check Your Agents is an open-source accountability protocol for multi-agent work.** It is a lightweight,
tool-independent record of what AI agents were asked to do, what they report doing, the evidence behind those
reports, and what remains for a person to decide.

> Your agent says it's done. Here's how to check.

**Status: 0.1 in progress.** Nothing here is ready to use yet. The core of 0.1 is the protocol, a paste-in block,
a reference ledger, a ledger skill and a compatibility guide.

## Where to look

- [Product requirements](docs/prd.md): what 0.1 is, who it is for, and the protocol (Appendix A, frozen as
  protocol 0.1).
- [Protocol 0.1](docs/protocol.md): the rules agents follow, with a reader's guide, a template and examples.
- [Build plan](docs/build-plan.md): what 0.1 delivers, in what order, and how each piece is checked.
- [Reference ledger](docs/reference-ledger.md): a worked, synthetic ledger on real GitHub comments. It shows every protocol
  test case except the planted instruction, which the ledger skill's agent runs test.
- [The agent-ledger skill](docs/skills/agent-ledger.md): a skill that keeps the ledger for tools that load skills, such
  as Claude Code and Codex.
- [The collect-reviews skill](docs/skills/collect-reviews.md): a read-only companion that gathers every review of a pull
  request into one checked findings table, and leaves every decision to a person.
- [The verify-claims skill](docs/skills/verify-claims.md): a read-only companion that checks each factual claim in a
  document, pull request description or OUTCOME entry against the repository, with a verdict and the check behind it.
- [Paste-in block](docs/paste-in-block.md): instructions you paste into any agent so that it keeps the ledger, with
  nothing installed.
- [Compatibility](docs/compatibility.md): which tools were tested at which of the four levels, counted from the graded runs.
- [Comparison](docs/comparison.md): how MAC and Multi-Agent Ledger compare with 0.1, and what each does better.
- [Check suite](docs/checks.md): every check `cya-check` runs, its rules, and how to run it.
- [Agent ledger](../../issues/1): this repository's own ledger, kept under the protocol.

The quick start, skills and security pages will be added under [`docs/`](docs/) as 0.1 is built.

## Licence

[MIT](LICENSE).
