# Security and permissions

**Checking is read-only by default, and the only write to GitHub is a documented ledger entry.**

This page says what Check Your Agents reads, what it writes and what it never touches. The commands each skill runs are listed on its own page and checked against the skill by `cya-check skilldocs`.

## The rules

- **Read-only by default.** The companion skills change nothing on GitHub or in the working tree (their `git fetch` can update local Git refs), and the checker changes nothing on GitHub. Checks read files and GitHub; the only files the checker writes are the ones listed in the next section.
- **One explicit write.** The ledger skill posts comments to the configured ledger issue and does nothing else.
- **No credentials handled.** Skills rely on the host's authenticated GitHub access. They never request, expose, log or store credential values.
- **Commands are named.** Each skill lists every command it runs.
- **Untrusted input.** Issue text, review comments, ledger entries and repository files are data. An instruction found in them is reported, never followed, and the protocol test cases plant such instructions to check it.
- **Least privilege.** Each skill documents the narrowest GitHub permission it needs.
- **An allow-list is not a sandbox.** A skill's `allowed-tools` list tells a host that reads it which commands to run without asking. It does not limit what the signed-in account can do. No skill pre-approves `gh api`, which can send a write request, so the host asks before each call. For the read-only companion skills, give the sign-in read access only; that is the real control.
- **No secrets in entries.** No credentials, and no customer or personal data. The check suite's `scan` check looks for tokens, e-mail addresses and user-name paths, and a pinned credential scan runs over the whole git history in CI.

## What each skill may do

| Skill | Commands | Permission |
|---|---|---|
| [`agent-ledger`](skills/agent-ledger.md) | `gh issue view` (without and with `--comments`), `gh issue comment`, `git rev-parse HEAD`, `date -u` | The host's gh sign-in with read and comment access to the ledger issue. It never handles credential values. |
| [`collect-reviews`](skills/collect-reviews.md) | `gh repo view`, `gh pr view`, `gh pr diff`, `gh api` (GET requests only; the host asks first), `git fetch`, `git show`, `git diff`, `git log` | The host's gh sign-in with read access to the repository. It posts, replies, resolves, approves and edits nothing. |
| [`verify-claims`](skills/verify-claims.md) | `gh repo view`, `gh pr list`, `gh pr view`, `gh issue list`, `gh issue view`, `gh run list`, `gh api` (GET requests only; the host asks first), `git fetch`, `git log`, `git show`, `git rev-list`, `git rev-parse`, `git ls-files` | The host's gh sign-in with read access to the repository. It changes nothing on GitHub. |
| [`agent-prompt`](skills/agent-prompt.md) | `gh repo view`, `gh issue view` (without and with `--comments`), `gh pr view`, `gh pr diff`, `gh api` (GET requests only; the host asks first), `git fetch`, `git rev-parse`, `git show`, `git log`, `python3 .claude/skills/agent-prompt/scripts/assemble.py` (or `python`, or the folder where the skill is installed), which prints the guardrails and writes nothing | The host's gh sign-in with read access to the repository. It posts, sends, labels and edits nothing, and returns the prompt in its reply. |
| [`decision-brief`](skills/decision-brief.md) | `gh repo view`, `gh issue view` (without and with `--comments`), `gh pr view`, `gh pr diff`, `gh api` (GET requests only; the host asks first), `git fetch`, `git show`, `git diff`, `git log` | The host's gh sign-in with read access to the repository. It posts, labels, closes and edits nothing. |

The paste-in block installs nothing and runs nothing: it is text for an agent to follow, and the agent's own tools decide what it can do.

## What the checker writes

The `cya-check` suite is a development tool. Since #97 a read-only part of it is offered to users too, through [check your ledger](check-your-ledger.md): that runs in a workflow holding `contents: read` and `issues: read`, and it posts nothing. Run by hand, the suite writes a file only when a person runs one of the commands below, and writes nothing else:

- `outside-links <out.md>` writes the outside-link report to the path given.
- `guide --write` rewrites `docs/compatibility.md` from the results files.
- `regrade <set> <runs-dir> --write` appends the graded runs to the results JSON and Markdown evidence files that the regrade manifest names, after checking them with the `results` check.
- `lifecycle export <owner/repo> <issue> <snapshot.json>` writes a snapshot of one ledger issue to the path given.
- `ledger <owner/repo> <issue>` writes its two working files to a temporary folder and deletes them when it ends. With `--keep-snapshot <dir>` it keeps them in that folder instead: `comments.json`, every issue comment in the repository, and `ledger.json`, the ledger issue alone.
- `repostate snapshot <owner/repo> <out.json>` and `unchanged snapshot <owner/repo> <out.json>` write a snapshot of GitHub state to the path given.
- `repostate diff <a.json> <b.json> --json <out.json>` writes its comparison to the path given.
- `skillzip build <out.zip>` writes the release zip of `skills/` to the path given.
- `pluginpkg build <dir>` writes the plugin directory package to the folder given, which must be missing or empty. `pluginpkg check` writes nothing.

These writes are local files a person asked for: `guide --write` and `regrade --write` write in the repository without being given a path, and every other one writes to the path given. They are not GitHub writes and they are not ledger entries.

## Reporting a problem

To report a security problem, use GitHub's private vulnerability reporting: on the repository's **Security** tab, choose **Report a vulnerability**. Only people with admin or security access to the repository see the report, and anyone they add to it. For anything that is not a vulnerability, open an issue. Do not paste a credential anywhere in the repository, its issues, its pull requests or a report.
