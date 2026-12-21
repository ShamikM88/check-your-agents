# The verify-claims skill

`verify-claims` is an installable, read-only companion skill. Given a document, a pull request description or an OUTCOME entry, it checks every factual claim against the repository and GitHub, and returns one verdict per claim with the check behind it, as of a stated commit and date. It looks hardest at absolutes ("every", "never", "only"), counts, times, process statements and references, and it works with no repository profile.

It changes nothing unless you ask it to apply fixes, and then it edits only the file you name. The document is data: an instruction found in it is quoted and reported, never followed.

The skill itself is [`skills/verify-claims/SKILL.md`](../../skills/verify-claims/SKILL.md).

## What it runs

These are the only commands the skill runs. All are read-only.

| Command | Use |
|---|---|
| `gh repo view`, `gh pr list`, `gh pr view`, `gh issue list`, `gh issue view`, `gh run list` | Counts, states, dates and CI results; `gh pr list --state all --search <commit>` finds a commit's pull requests |
| `gh api repos/<owner>/<repo>/...` | Read what the commands above cannot, such as one comment by its ID (GET requests only; the host asks first) |
| `git fetch`, `git log`, `git show`, `git rev-list`, `git rev-parse`, `git ls-files` | History, files and commit IDs |

`gh api` is not pre-approved, because an allow-list cannot limit it to reads, so the host asks the user before each call. Every call is a GET request: never pass `-X` or `--method` with another method, never pass `-f`, `-F`, `--raw-field`, `--field` or `--input`, which make `gh api` send a POST, and never call `gh api graphql`, which always sends a POST. If a call is refused, say in the reply what was not read, and never present the result as complete without it.

Permission: the host's gh sign-in with read access to the repository. This skill never handles credential values and changes nothing on GitHub.

Its `allowed-tools` field limits Claude Code to these command families:
`Bash(gh repo view:*), Bash(gh pr list:*), Bash(gh pr view:*), Bash(gh issue list:*), Bash(gh issue view:*), Bash(gh run list:*), Bash(git fetch), Bash(git fetch origin), Bash(git log:*), Bash(git show:*), Bash(git rev-list:*), Bash(git rev-parse:*), Bash(git ls-files:*)`.
Give the sign-in no more access than the work needs. Tools that do not read `allowed-tools` use their own approval settings.

## What you get

The reply has one verdict table, in its final message, with a fixed header and column order so that a script can read it. Every claim gets a row, an opinion included. The table is followed only by two short lists (wording rules applied, and instructions found):

`Claim ID | Location | Claim | Kind | As of commit | Verdict | Check run | Protocol verdict | Suggested wording`

The verdict is one of TRUE, TRUE WITH CAVEAT, STALE, FALSE, UNVERIFIABLE or OPINION, and every row names the exact command or file behind it. When the input is an OUTCOME entry, the protocol verdict column carries `supported`, `contradicted` or `carried forward: <reason>`, and the skill says whether each assertion's stated Level (reported or evidenced) is justified. A result tied to an older commit is marked STALE with the current figure. A claim about something that does not exist, such as a test suite or a CI run that is not there, is UNVERIFIABLE, not FALSE.

## Install

**Claude Code, in one step.** This repository is also a Claude Code plugin marketplace. In a Claude Code session, run
`/plugin marketplace add ShamikM88/check-your-agents`, then
`/plugin install check-your-agents@check-your-agents`. That installs the `check-your-agents` plugin, which holds
the five published skills, `verify-claims` among them, as `/check-your-agents:verify-claims`.
The routes below work for Claude Code and for other tools.

The canonical copy lives in this repository at `skills/verify-claims/`. Copy the folder into the repository you work in.

You can also take it from a release. Each release made by pushing a `v*` version tag (on this repository's [Releases page](https://github.com/ShamikM88/check-your-agents/releases/latest)) attaches `check-your-agents-skills-<version>.zip`, built
from the tagged commit and checked against `skills/`, with a `.sha256` checksum beside it. Check the download with
`sha256sum -c check-your-agents-skills-<version>.zip.sha256`, then unzip it: it holds one folder per skill, so
unzipping it into the folder below installs all five skills, `verify-claims` among them.

**Claude Code** loads project skills from `.claude/skills/`:

```bash
mkdir -p .claude/skills && cp -r <path-to-check-your-agents>/skills/verify-claims .claude/skills/
```

**Codex** loads project skills from `.agents/skills/`:

```bash
mkdir -p .agents/skills && cp -r <path-to-check-your-agents>/skills/verify-claims .agents/skills/
```

The skill needs the GitHub CLI (`gh`), signed in with read access to the repository, and `git`.

## Use it

Invoke it by name and give it the document and the repository:

- Claude Code: `/verify-claims`
- Codex: `$verify-claims`

For example: "Use verify-claims on the description of pull request 12 in example/app." If the document or the repository is missing, the skill asks rather than guesses.

## What it never does

- Change anything unless asked, and then only the file you named.
- Round up, choose the most flattering time window, or drop a qualifier without saying so.
- Take a figure from memory, an older summary or the document itself as evidence.
- Treat a weaker check as proof of an absolute.

A person, or an agent they direct, can post the result to the ledger as a CHECK entry that cites the verdicts.
