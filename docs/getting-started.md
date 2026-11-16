# Getting started

**A new user should get a first valid claim within 15 minutes, with nothing to install.** That time is a target that a timed run checks; see the release plan in the [product requirements](prd.md).

1. **Read the README and the reference ledger.** The [README](../README.md) says what this is. The [reference ledger](reference-ledger.md) shows a worked, synthetic ledger on real GitHub comments.
2. **Open a GitHub issue as the ledger,** using the template in the [protocol](protocol.md). One issue holds the whole ledger for a repository.
3. **Add the paste-in block** to the agent's prompt or to its `AGENTS.md`. The [paste-in block](paste-in-block.md) is plain text; nothing is installed.
4. **Give the agent a small task** with a task ID (for example `owner/repo#12`) and ask it to post a claim on the ledger issue.
5. **Check the claim** against the schema in the protocol. If you have Go, `go run ./cmd/cya-check entries <ledger.md>` checks an exported ledger.
6. **When the agent reports an outcome,** open its evidence link and confirm it matches the head commit.

The skills are optional at this point. Add the [agent-ledger skill](skills/agent-ledger.md) when you want a tool that loads skills to keep the ledger for you.
