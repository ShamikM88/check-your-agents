# Documentation

Every page in `docs/` and `docs/skills/`, in the order a new reader needs them.

## Start here

- [Getting started](getting-started.md): a first valid claim with nothing to install. A timed run by a fresh agent posted its first valid claim in under a minute ([#10](../../issues/10)).
- [Paste-in block](paste-in-block.md): instructions you paste into any agent so that it keeps the ledger.
- [Reference ledger](reference-ledger.md): a worked, synthetic ledger on real GitHub comments.
- [Check your ledger](check-your-ledger.md): check a ledger issue in your own repository, with no Go and no clone (#97).
- [Compatibility](compatibility.md): which tools were tested at which of the four levels, counted from the graded runs.
- [Security and permissions](security.md): what is read, what is written, and what is never touched.

## The protocol

- [Protocol 0.3](protocol.md): the rules agents follow, with a reader's guide, a template and examples. [Protocol
  0.2](protocol-0.2.md) is kept for ledgers that state 0.2, and [protocol 0.1](protocol-0.1.md) for ledgers that state
  0.1 or no version.
- [Product requirements](prd.md): the plan for 0.3.
- [Product requirements for 0.1 and 0.2](prd-0.2.md), frozen: what 0.1 is, who it is for, and the protocol itself (Appendix A, protocol 0.2; 0.1 is kept in [protocol-0.1.md](protocol-0.1.md)).
- [Protocol 0.2 draft](protocol-0.2-draft.md): proposed changes for 0.2, with the decisions taken so far. Not part of the protocol.

## Skills

- [The agent-ledger skill](skills/agent-ledger.md): keeps the ledger for tools that load skills, such as Claude Code. Codex uses the same skill format, but no Codex run was made for 0.1.
- [The collect-reviews skill](skills/collect-reviews.md): a read-only companion that gathers every review of a pull request into one checked findings table.
- [The verify-claims skill](skills/verify-claims.md): a read-only companion that checks each factual claim against the repository, with a verdict and the check behind it.
- [The agent-prompt skill](skills/agent-prompt.md): a draft for 0.3. A read-only companion that writes a complete prompt for another agent, with the live repository state and the full guardrails.
- [The decision-brief skill](skills/decision-brief.md): a draft for 0.3. A read-only companion that explains each open decision with lettered options, their costs and one recommendation.

## How it is built and checked

- [Build plan](build-plan.md): what 0.1 delivers, in what order, and how each piece is checked.
- [Check suite](checks.md): every check `cya-check` runs, its rules, and how to run it.
- [Comparison](comparison.md): how MAC and Multi-Agent Ledger compare with 0.1.
- [Google Docs ledger pilot](google-docs-pilot.md): what a trial of a ledger kept in a Google Doc found, and its limits. Findings only, not a supported feature.
- [Outside-link report](link-report.md): every outside link in the pages, with the status seen on the date shown.
