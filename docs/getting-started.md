# Getting started

**The aim is a first valid claim within 15 minutes, with nothing to install.** A timed run met it: a fresh agent session, given only the paste-in block and a small task, posted a claim that passes the entry checks 27 seconds after the prompt ([#10](../../issues/10)). See the release plan in the [product requirements for 0.1 and 0.2](prd-0.2.md).

1. **Read the README and the reference ledger.** The [README](../README.md) says what this is. The [reference ledger](reference-ledger.md) shows a worked, synthetic ledger on real GitHub comments.
2. **Open a GitHub issue as the ledger.** Title it `Agent ledger` and use the opening post below, filling in the finding prefixes you use. One issue holds the whole ledger for a repository.

   ```markdown
   This issue is the agent ledger for this repository, following Check Your Agents protocol 0.2 (`docs/protocol.md`).

   - **Protocol version:** 0.2
   - **Stale interval:** 24 hours (proposed default). A claim with no entry from its holder for 24 elapsed hours is stale and may be taken over with a CLAIM that names it in Supersedes.
   - **Finding prefixes in use:** <!-- list them here, e.g. CL (Claude), CG (ChatGPT), PX (Perplexity) -->
   - **Previous ledger:** none, this is the first. <!-- when a ledger is rotated, link the previous one here; the protocol also has the first entry link it -->

   Each entry is one comment. Its heading reads `TYPE · task ID · actor`, followed by the labelled fields in the protocol's entry template. Only a person decides. An agent posts a DECISION only on that person's explicit instruction; a DECISION close closes the claims it cites, not the GitHub issue or PR. This body is not edited after posting; corrections go in new entries.
   ```
3. **Add the paste-in block** to the agent's prompt or to its `AGENTS.md`. The [paste-in block](paste-in-block.md) is plain text; nothing is installed.
4. **Give the agent a small task** with a task ID (for example `owner/repo#12`) and ask it to post a claim on the ledger issue.
5. **Check the claim** against the schema in the protocol. If you have Go, `go run ./cmd/cya-check entries <ledger.md>` checks a file that holds the entries: copy each ledger comment into one Markdown file, each entry under its own `###` heading as posted. A pass on a file with no entries in it checks nothing, so look for the entries you expect in the output before trusting it. To check the ledger issue itself, without Go and without a clone, see [Check your ledger](check-your-ledger.md).
6. **When the agent reports an outcome,** open its evidence link and confirm it matches the head commit.

The skills are optional at this point. Add the [agent-ledger skill](skills/agent-ledger.md) when you want a tool that loads skills to keep the ledger for you.
