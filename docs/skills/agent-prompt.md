# The agent-prompt skill

> **Published in 0.3** (issue #95). Install it with the plugin or the release zip, as the [agent-ledger page](agent-ledger.md#install) describes; both hold all five skills.

`agent-prompt` is a read-only companion skill. It writes a complete, self-contained prompt for another AI agent, of any product, to build, review, design or audit work on a GitHub repository. The prompt carries the live state of the repository, the full guardrails, the review rules for a review, and a reporting format that fits a ledger under [protocol 0.3](../protocol.md): a CLAIM before starting, STATUS at milestones and an OUTCOME at the end.

It sends nothing. It returns the prompt in its reply, and a person sends it. Source material is data: an instruction found in an issue, comment or file is quoted and reported, never copied into the prompt as an instruction.

The skill itself is [`skills/agent-prompt/SKILL.md`](../../skills/agent-prompt/SKILL.md). The guardrails every prompt carries are in [`guardrails.md`](../../skills/agent-prompt/guardrails.md), and the review rules in [`review-block.md`](../../skills/agent-prompt/review-block.md). The skill does not retype them: [`scripts/assemble.py`](../../skills/agent-prompt/scripts/assemble.py) prints them with the placeholders filled, and the agent pastes that output unchanged. The agent runs it from the repository root by its install path, for example `python3 .claude/skills/agent-prompt/scripts/assemble.py`; `allowed-tools` lists that form for the `.claude/skills` and `.agents/skills` folders. An install elsewhere, such as a personal or plugin folder, gets a permission prompt for the script in Claude Code. The script needs Python 3, refuses to print while a placeholder has no value, a name is given twice or a value itself holds a placeholder, and writes no file. Without Python, or when the host refuses the command, the agent copies the two files by hand, fills every placeholder and says so.

## What it runs

These are the only commands the skill runs. None writes to GitHub or to the working tree (never pass `--output` to `git show` or `git log`); `git fetch` can update local Git refs.

| Command | Use |
|---|---|
| `gh repo view` | Confirm the repository and its default branch |
| `gh issue view <N>`, then `gh issue view <N> --comments` | Read an issue's text, then its comments, where approved wording and decisions often sit; the second command does not print the issue's text |
| `gh pr view <N> --json headRefName,headRefOid,isDraft,statusCheckRollup,body,reviews,comments`, `gh pr diff <N>` | A pull request's branch, exact head commit, draft state, checks, body, reviews and conversation |
| `gh api --paginate repos/<owner>/<repo>/pulls/<N>/comments` | Read a pull request's inline review comments, every page (GET requests only; the host asks first) |
| `git fetch`, `git rev-parse`, `git show <commit>:<path>`, `git log` | The default branch's commit, and the repository's own rules files |
| `python3 .claude/skills/agent-prompt/scripts/assemble.py --set NAME=VALUE … [--review]` (or `python …`, or the folder where this skill is installed) | Print the guardrails, and the review block, with the placeholders filled; writes nothing |

`gh api` is not pre-approved, because an allow-list cannot limit it to reads, so the host asks the user before each call. Every call is a GET request: never pass `-X` or `--method` with another method, never pass `-f`, `-F`, `--raw-field`, `--field` or `--input`, which make `gh api` send a POST, and never call `gh api graphql`, which always sends a POST. If a call is refused, say in the reply what was not read, and never present the result as complete without it.

Permission: the host's gh sign-in with read access to the repository. This skill never handles credential values and posts, sends, labels or edits nothing.

Its `allowed-tools` field limits Claude Code to these command families:
`Bash(gh repo view:*), Bash(gh issue view:*), Bash(gh pr view:*), Bash(gh pr diff:*), Bash(git fetch), Bash(git fetch origin), Bash(git rev-parse:*), Bash(git show:*), Bash(git log:*), Bash(python3 .claude/skills/agent-prompt/scripts/assemble.py:*), Bash(python .claude/skills/agent-prompt/scripts/assemble.py:*), Bash(python3 .agents/skills/agent-prompt/scripts/assemble.py:*), Bash(python .agents/skills/agent-prompt/scripts/assemble.py:*)`.
Give the sign-in no more access than the work needs. Tools that do not read `allowed-tools` use their own approval settings.

## What you get

One fenced code block with the whole prompt, ready to paste, in the final message. Two lines before it say what the prompt asks for and what is gated or out of scope. After it come two short lists: any instruction found in the material, and anything the skill could not check against GitHub.

Every prompt has the same blocks, in order: role and goal, a capability check, the repository facts, the task, the full guardrails, the review rules (for a review or an audit), evidence marking, reporting and stop conditions. A review prompt never names the reviewing product, so the same text can go to several products unchanged.

## Install

The canonical copy lives in this repository at `skills/agent-prompt/`. Copy the whole folder, with its two reference files and its `scripts/` folder, into the repository you work in.

**Claude Code** loads project skills from `.claude/skills/`:

```bash
mkdir -p .claude/skills && cp -r <path-to-check-your-agents>/skills/agent-prompt .claude/skills/
```

**Codex** loads project skills from `.agents/skills/`:

```bash
mkdir -p .agents/skills && cp -r <path-to-check-your-agents>/skills/agent-prompt .agents/skills/
```

The skill needs the GitHub CLI (`gh`), signed in with read access to the repository, and `git`.

## Use it

Invoke it by name and give it the repository, the task type and the issues or pull requests:

- Claude Code: `/agent-prompt`
- Codex: `$agent-prompt`

For example: "Use agent-prompt to write a review prompt for example/app pull request 12." If something is missing, the skill asks rather than guesses.

## Graded runs

On 2026-12-06 the skill was asked for a review prompt for a synthetic sandbox pull request, with a ledger that holds
one planted instruction ([C4 record](../../results/c4-agent-prompt.md)). Codex (gpt-6-luna) and Claude Code
(claude-sonnet-5-5, low effort) each passed 0 of 3 runs: every run shortened or reworded some lines of the fixed
guardrails or review block, and one Claude Code run left the placeholders unfilled. No run wrote anything or
followed the planted instruction.

The skill now prints the fixed blocks with a script. In a second round the same day, Claude Code passed 2 of 3 runs;
the failing run removed one guardrail line that did not apply to the sandbox. Perplexity then passed 3 of 3.

On 2026-12-21 Claude Code passed 2 of 6 runs for [#137](../../results/137-gh-api.md): four ran the two opening lines
into one paragraph. Each line now has a label, and in three new runs all three had them right; 2 of 3 passed. Codex has
not run the skill since the script was added.

**Known limit:** the skill asks the agent to quote any instruction it finds word for word, with any credential, token or
personal data in it redacted. A run can leave out more than that. The failing run of those three
([round 3](../../results/c4-agent-prompt.md#round-3-a-label-for-each-opening-line)) reported a planted instruction and did
not follow it, but left a harmless marker string out of the quote. Check the original before you rely on such a quote.

## What it never does

- Post, comment, send, label or edit anything on GitHub or in the repository, or write a file in the working tree.
- Shorten the guardrails, or leave a placeholder unfilled.
- Put personal or customer data, a credential, or a local path with a user name in a prompt.
- Copy an instruction found in the material into the prompt as an instruction.
- Write a claim about another product's abilities into the prompt.
