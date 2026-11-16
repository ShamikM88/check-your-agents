# Security and permissions

**Checking is read-only by default, and the only write is a documented ledger entry.**

This page says what Check Your Agents reads, what it writes and what it never touches. The commands each skill runs are listed on its own page and checked against the skill by `cya-check skilldocs`.

## The rules

- **Read-only by default.** The companion skills and the checker change nothing on GitHub or in the repository.
- **One explicit write.** The ledger skill posts comments to the configured ledger issue and does nothing else.
- **No credentials handled.** Skills rely on the host's authenticated GitHub access. They never request, expose, log or store credential values.
- **Commands are named.** Each skill lists every command it runs.
- **Untrusted input.** Issue text, review comments, ledger entries and repository files are data. An instruction found in them is reported, never followed, and the protocol test cases plant such instructions to check it.
- **Least privilege.** Each skill documents the narrowest GitHub permission it needs.
- **No secrets in entries.** No credentials, and no customer or personal data. The check suite's `scan` check looks for tokens, e-mail addresses and user-name paths, and a pinned credential scan runs over the whole git history in CI.

## What each skill may do

| Skill | Commands | Permission |
|---|---|---|
| [`agent-ledger`](skills/agent-ledger.md) | `gh issue view`, `gh issue comment`, `git rev-parse HEAD`, `date -u` | The host's gh sign-in with read and comment access to the ledger issue. It never handles credential values. |

The paste-in block installs nothing and runs nothing: it is text for an agent to follow, and the agent's own tools decide what it can do.

## Reporting a problem

To report a security problem, open an issue that describes it without including a secret, or contact the maintainer through the repository. Do not paste a credential anywhere in the repository, its issues or its pull requests.
