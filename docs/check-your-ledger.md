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

- **A pass** ends `cya-check: OK`. The claim state, `Open claims:` and `Closed claims:`, comes from the last step, the lifecycle audit; the entries check does not print it.
- **A fail** ends `cya-check: FAILED (n problem(s))`, with one line per problem and the rule it broke. The run does not stop there: the export and the lifecycle audit still run, so the same run separates `Blockers:` from `Advisories:`, and the job fails all the same.
- **If the first step fails**, the one that reads the issue comments from GitHub, the two lifecycle steps are skipped: there is nothing for them to read. That failure is about access to the repository, not about the ledger.

Each step reports its own result, and the job's conclusion is the overall result: read the steps for what broke, and trust the conclusion for whether the ledger passed. The checks read the issue twice, once for the entries check and again for the lifecycle export, so a ledger edited between those two reads can fail the first step and pass the second in the same run. That gap is why the conclusion, not the last line printed, is the answer.

A failure is a fact about the ledger, not about the workflow. The rules are in [the protocol](protocol.md), and [the reference ledger](reference-ledger.md) shows a ledger that passes.

The `protocol` input matters. `cya-check` reads 0.1 by default, so a 0.2 ledger checked without `"0.2"` is read by the older rules and can pass when it should not. If your opening post says `Protocol version: 0.2`, pass `0.2`.

## What it never does

It posts no comment, edits no entry, opens no pull request, and needs no token of yours to paste. It holds two permissions, `contents: read` and `issues: read`, and uses the run's own token for the one command that reads GitHub. Read [security and permissions](security.md) for what the whole kit reads and writes.

## Check it by hand

If you cannot use Actions, the same check runs from a clone. You need Go and `gh`, signed in with read access to the repository:

```bash
go run ./cmd/cya-check unchanged snapshot <owner/repo> <comments.json>
go run ./cmd/cya-check entries --comments <comments.json> --issue <issue> --protocol 0.2
go run ./cmd/cya-check lifecycle export <owner/repo> <issue> <snapshot.json>
go run ./cmd/cya-check lifecycle audit <snapshot.json> --protocol 0.2
```

Replace `<owner/repo>` with the repository that holds the ledger, `<issue>` with the issue number, and the two file names with paths you choose. Each command exits `0` on a pass, `1` on a problem and `2` on a usage error.

`unchanged snapshot` records every issue comment in the repository, not only the ledger's, so keep the file out of Git and delete it when you are done.

## What it cannot tell you

It checks that the ledger follows the protocol. It cannot tell you whether the work the ledger describes is any good, and it cannot check a ledger in a private repository you have no read access to. The [reference ledger](reference-ledger.md)'s live issues are in a private sandbox until it opens (#41), so nobody outside can run this against them yet.
