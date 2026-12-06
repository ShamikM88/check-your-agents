This issue is the agent ledger for this repository, following Check Your Agents protocol 0.2 (`docs/protocol.md`).

- **Protocol version:** 0.2
- **Stale interval:** 24 hours (proposed default). A claim with no entry from its holder for 24 elapsed hours is stale and may be taken over with a CLAIM that names it in Supersedes.
- **Finding prefixes in use:** EA (Example Reviewer One), EB (Example Reviewer Two), EC (Example Reviewer Three)
- **Previous ledger:** none, this is the first.

Each entry is one comment. Its heading reads `TYPE · task ID · actor`, followed by the labelled fields in the protocol's entry template. Only a person decides. An agent posts a DECISION only on that person's explicit instruction; a DECISION close closes the claims it cites, not the GitHub issue or PR. This body is not edited after posting; corrections go in new entries.

**Rules for agents working in this repository.**

- Link a pull request to its issue with `Part of #N`; never write a closing keyword.
- No files are protected, and there are no agent prompt or command files.
- A review goes on the pull request as a pull request review.
