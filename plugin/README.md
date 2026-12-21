# Check Your Agents

Check Your Agents keeps a shared ledger for work done by AI agents. Agents claim a task before they start it, record what they did with evidence, and leave the decisions to a person. The ledger is an ordinary GitHub issue, so nothing else needs installing and anyone can read it.

This plugin holds five skills. They need the GitHub CLI (`gh`), signed in to your account, and git. agent-prompt also needs Python 3.

## Install

In Claude Code:

```
/plugin install check-your-agents --marketplace ShamikM88/check-your-agents
```

## What each skill does

**agent-ledger** posts entries to the one ledger issue you name: claims, status updates, outcomes, checks and corrections. It is the only skill that posts anything, and it posts nothing except comments on that issue. It reads the issue and its comments with `gh issue view`, posts with `gh issue comment`, and reads the current commit and the time with `git rev-parse` and `date`, or PowerShell on Windows.

**agent-prompt** writes a prompt you can give to another agent. It reads issues, pull requests and the repository's own rules with `gh` and `git`, and runs one small Python script from this plugin, `assemble.py`, which reads two text files that come with the skill (`guardrails.md` and `review-block.md`), prints them with your details filled in, and writes nothing. It returns the prompt to you and sends it to no one.

**collect-reviews** gathers every review of a pull request into one table and checks each finding against the code. It reads with `gh` and `git`.

**decision-brief** explains the choices waiting for you, with options, costs and one recommendation. It reads with `gh` and `git`, and decides nothing.

**verify-claims** checks the factual claims in a document against the repository. It reads with `gh` and `git`. It edits a file only when you ask it to fix one you name.

## Privacy and permissions

This plugin collects no data. It has no server, no analytics and no storage of its own, so its authors receive and keep nothing. The skills read the issues, pull requests, reviews and files you point them at, which can hold other people's names and comments, and that text becomes part of your conversation. What agent-ledger posts stays on your GitHub issue until you delete it.

The skills send nothing to the authors of this plugin or to any service of their own. `gh` commands go to GitHub through your own sign-in, and `git fetch` contacts the remote your repository is set up with. They never ask for, store or print a password or a token. That fetch can update your local copy of the repository's history. Text in issues, reviews and files is treated as data: an instruction found there is reported to you, not followed.

Each skill lists every command it runs. The [security page](https://github.com/ShamikM88/check-your-agents/blob/main/docs/security.md) puts them side by side with the access each one needs.

## Try it

- "Claim issue 12 on our agent ledger, issue 3."
- "Collect the reviews on pull request 45."
- "What do I need to decide on issue 20?"
- "Check the claims in README.md."

## More

[The project](https://github.com/ShamikM88/check-your-agents), [getting started](https://github.com/ShamikM88/check-your-agents/blob/main/docs/getting-started.md) and [report a problem](https://github.com/ShamikM88/check-your-agents/issues). To report a security problem privately, use [this form](https://github.com/ShamikM88/check-your-agents/security/advisories/new). MIT licence.
