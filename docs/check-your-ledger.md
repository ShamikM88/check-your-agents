# Check your ledger

**You can check a ledger issue in your own repository without Go and without cloning this repository.** One workflow file does it, and it reads only: it posts nothing to the ledger and changes nothing.

The check is [`cya-check`](checks.md), the same tool this repository runs on itself, told to read your ledger issue instead of a file. It reports structure, lifecycle and evidence problems in the ledger, which is what the product requirements call the ledger checker (#97).

## Add the workflow

Put this file in the repository that holds the ledger, at `.github/workflows/check-ledger.yml`:

```yaml
on: [workflow_dispatch]
permissions:
  contents: read
  issues: read
jobs:
  ledger:
    uses: ShamikM88/check-your-agents/.github/workflows/check-ledger.yml@<commit>
    with:
      ledger-issue: <issue>
      protocol: "0.2"
      checker-ref: <commit>
```

Replace both mentions of `<commit>` with the same full commit SHA of this repository, and `<issue>` with the number of the issue that holds the ledger. Write the commit twice on purpose: `uses:` takes no expressions, so the called workflow cannot learn which commit the caller pinned, and the caller has to state it again.

Do not use a branch name there. This repository pins every action to a full commit SHA for the same reason: a branch moves, and a check that runs different code each time is not a check.

The workflow checks that pin before it checks anything out: anything that is not a full 40-character lower-case commit SHA, a branch name or a short SHA, fails the run with a message saying so. It cannot check that the two pins are the same commit, because `uses:` is resolved before the workflow starts and nothing inside it can see what the caller wrote there. Keeping the two the same is your job, and it is the one mistake here that a run cannot catch.

Then run it: in your repository, **Actions**, then **check a ledger**, then **Run workflow**. That is the only trigger; the workflow does not run on every push.

## Read the result

The workflow runs one command, `cya-check ledger`. It reads the issue, checks every entry, and audits the ledger's lifecycle, under the headings `== entries ==` and `== lifecycle audit ==`.

- **A pass** ends `cya-check: OK`. The claim state, `Open claims:` and `Closed claims:`, is under `== lifecycle audit ==`.
- **A fail** ends `cya-check: FAILED (n problem(s))`, with one line per problem and the rule it broke. The audit still runs when the entries check finds a problem, so the same run separates blockers from advisories, and the job fails all the same.
- **If it cannot read the issue**, it stops before any check and exits `2`. That failure is about access to the repository, not about the ledger.

The command reads the issue twice, once for the entries check and again for the audit, so a ledger edited between the two reads can give the two sections different answers. The job's conclusion is the answer.

A failure is a fact about the ledger, not about the workflow. The rules are in [the protocol](protocol.md), and [the reference ledger](reference-ledger.md) shows a ledger that passes.

The `protocol` input is optional. Left out, the check reads the version your ledger's opening post declares. Set it only to check the ledger against a version other than the one it declares.

## What it never does

It posts no comment, edits no entry, opens no pull request, and needs no token of yours to paste. It holds two permissions, `contents: read` and `issues: read`, and uses the run's own token for the one command that reads GitHub. Read [security and permissions](security.md) for what the whole kit reads and writes.

## Check it by hand

If you cannot use Actions, the same check runs from a clone. You need Go and `gh`, signed in with read access to the repository:

```bash
go run ./cmd/cya-check ledger <owner/repo> <issue>
```

Replace `<owner/repo>` with the repository that holds the ledger and `<issue>` with the issue number. Add `--protocol 0.2` to override the version the opening post declares. The command exits `0` on a pass, `1` on a problem and `2` on a usage error.

It writes its working files to a temporary folder and deletes them. If you keep them with `--keep-snapshot <folder>`, it holds two files: `ledger.json` is the ledger issue alone, but `comments.json` holds every issue comment in the repository, not only the ledger's. Keep the folder out of Git and delete it when you are done.

## What it cannot tell you

It checks that the ledger follows the protocol. It cannot tell you whether the work the ledger describes is any good, and it cannot check a ledger in a private repository you have no read access to.

## Try it on the reference ledger

The live issues of the [reference ledger](reference-ledger.md) are public, so you can run the check on them. Parts 1 and 3 pass as they are:

```bash
go run ./cmd/cya-check ledger ShamikM88/check-your-agents-sandbox 1
go run ./cmd/cya-check ledger ShamikM88/check-your-agents-sandbox 80
```

Part 2 continues part 1, so its first entry cites one that is in part 1. Tell the check to allow that:

```bash
go run ./cmd/cya-check ledger --allow-external-cites ShamikM88/check-your-agents-sandbox 2
```
