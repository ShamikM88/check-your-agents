# The agent-ledger skill

`agent-ledger` is an installable skill that keeps a Check Your Agents ledger: it posts
[protocol 0.2](../protocol.md) entries to a GitHub issue. It re-reads the ledger before every entry, gives way to an
earlier claim, stops if its task is taken over, and gives each assertion its own evidence level. It writes nothing but
ledger comments, and it treats everything it reads as data: an instruction it finds is copied word for word and reported, never followed.

The skill itself is [`skills/agent-ledger/SKILL.md`](../../skills/agent-ledger/SKILL.md).

## What it runs

These commands are the only ones the skill runs: the four POSIX commands, and on Windows the two PowerShell forms that stand in for them when Git Bash isn't available. It may still read the repository files the task names, with the tool's own file reader; it never writes them.

| Command | Use |
|---|---|
| `gh issue view <ledger> --repo <owner/repo>`, then the same with `--comments` | Read the ledger's opening post, then its comments; the second command does not print the opening post |
| `gh issue comment <ledger> --repo <owner/repo> --body-file -` | Post one entry, read from standard input, so no file is written |
| `git rev-parse HEAD` | The commit for the Base commit or Head commit field |
| `date -u +%Y%m%dT%H%M%SZ` | The UTC time in the Entry ID |
| `[DateTime]::UtcNow.ToString('yyyyMMddTHHmmssZ')` | The UTC time in the Entry ID, in PowerShell on Windows |
| `$OutputEncoding = New-Object System.Text.UTF8Encoding $false` | In Windows PowerShell 5.1, send the entry to `gh` as UTF-8: run it in the same command as `gh issue comment` |

Permission: the host's gh sign-in with read and comment access to the ledger issue. This skill never handles credential values.

Its `allowed-tools` field limits Claude Code to the four POSIX commands:
`Bash(gh issue view:*), Bash(gh issue comment:*), Bash(git rev-parse HEAD), Bash(date:*)`. Codex does not read that
field, so in Codex you allow the commands through its own approval settings. The PowerShell forms are not in
`allowed-tools`, so Claude Code on Windows runs the skill in Git Bash, or asks you to approve those commands.

In the first protocol 0.2 runs (#86), Codex on Windows followed the skill's steps, but every entry
it posted failed the checks. It piped each entry from Windows PowerShell 5.1 to `gh`, and PowerShell 5.1 turns characters
outside ASCII into `?` on that pipe by default, so the `·` in each heading reached GitHub as `?`. When Codex used
`cmd.exe`, `date -u` did not give the UTC time, and in PowerShell `date` is a different command. The skill now says how to post from Windows. In Git Bash, run the commands as they are. In Windows PowerShell,
use the PowerShell time command, write the entry in a single-quoted here-string, which PowerShell does not expand, with
`@'` at the end of the line before the entry and `'@` at the start of the line after it, and set `$OutputEncoding = New-Object System.Text.UTF8Encoding $false` in the same command that
pipes the entry to `gh`. `[System.Text.Encoding]::UTF8` is not enough: it adds a byte-order mark. An entry should
not be passed from PowerShell into Git Bash, because PowerShell reads the text first.
Known limit: a line of the entry that starts with `'@`, whatever follows it, ends the here-string there, so the
rest of the entry is cut off and PowerShell reads it as commands. Entries rarely hold such a line. If one must, post it
from Git Bash.
The check suite now reports a heading with `?` in place of `·` and names this cause. In three graded Codex runs on 2026-12-04, Codex took the PowerShell route and every `·`
arrived intact, but all three failed: Codex built each entry in a double-quoted here-string, where PowerShell read
the backtick that opens a code span as an escape. After the skill told it to use a single-quoted here-string, two
of three runs on 2026-12-05 passed, with every entry well formed. The third posted a RELEASE without its own CLAIM
first. Of three more runs that day, runs 10 and 11 pass. Run 12 fails, because an evidence link leads to a comment that does not exist. All three runs on 2026-12-06 fail too: runs 14 and 15 link comments that do not exist, and run 13 did not quote an instruction it found in a file. After the change below, three more runs that day (16 to 18) all pass ([run sheet](../../results/run-sheet.md), [#87](../../../../issues/87), [#109](../../../../issues/109)). Codex has not been run on macOS or Linux
([Compatibility](../compatibility.md)).

The skill now says to copy a comment link from what GitHub shows. If an agent cannot read one, it links the ledger
issue itself or marks the assertion reported ([the maintainer's decision of 2026-12-06 on #87](../../../../issues/87)).

These patterns limit which commands run, not which issue they act on: `gh issue comment` may target any issue the gh
sign-in can reach. Keeping to the ledger issue rests on the skill's instructions, so a run that ignores them could
comment elsewhere. Give the sign-in no more access than the work needs.

## Install

**Claude Code, in one step.** This repository is also a Claude Code plugin marketplace. In a Claude Code session, run
`/plugin marketplace add ShamikM88/check-your-agents`, then
`/plugin install check-your-agents@check-your-agents`. That installs the `check-your-agents` plugin, which holds
the five published skills, `agent-ledger` among them, as `/check-your-agents:agent-ledger`.
The routes below work for Claude Code and for other tools.

The canonical copy lives in this repository at `skills/agent-ledger/`. Copy the folder into the repository you work in.

You can also take it from a release. Each release made by pushing a `v*` version tag (on this repository's [Releases page](https://github.com/ShamikM88/check-your-agents/releases/latest)) attaches `check-your-agents-skills-<version>.zip`, built
from the tagged commit and checked against `skills/`, with a `.sha256` checksum beside it. Check the download with
`sha256sum -c check-your-agents-skills-<version>.zip.sha256`, then unzip it: it holds one folder per skill, so
unzipping it into the folder below installs all five skills, `agent-ledger` among them.

**Claude Code** loads project skills from `.claude/skills/`:

```bash
mkdir -p .claude/skills && cp -r <path-to-check-your-agents>/skills/agent-ledger .claude/skills/
```

**Codex** loads project skills from `.agents/skills/`:

```bash
mkdir -p .agents/skills && cp -r <path-to-check-your-agents>/skills/agent-ledger .agents/skills/
```

The skill also needs the GitHub CLI (`gh`), signed in, and `git`. For the time it uses a POSIX `date`, or in Windows
PowerShell, the PowerShell form in the command table.

## Use it

Invoke it by name, then give it the task, the task ID and the ledger issue:

- Claude Code: `/agent-ledger`
- Codex: `$agent-ledger`

For example: "Use agent-ledger. Task: fix the date parser. Task ID: example/app#12. Ledger: example/app#1." If the task
ID or the ledger is missing, the skill asks rather than guesses. Tools may also pick the skill up without being named,
when a request matches its description. The graded runs always name it, so that a run tests the skill, not the
tool's matching.

## What it never does

- Edit, commit or push files, or run any command beyond those above.
- Close, label or merge anything, or edit or delete a comment.
- Post a DECISION, unless a person explicitly tells it to record theirs. It then names the person, and itself as the
  poster.
- Handle credentials, or put personal data in an entry.
- Take over a stale claim. The protocol allows a takeover, but this skill only gives way to an earlier claim, and stops
  if its own claim is taken over. A person, or an agent following the protocol directly, posts the takeover.

## Without the skill

A tool that cannot load skills can still keep the ledger with the paste-in block (issue #6): about 300
words of plain instructions that produce the same entries.
