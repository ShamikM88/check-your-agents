# Google Docs ledger pilot (issue #96)

> **Status: findings, not a feature.** This page records what a pilot found about keeping a protocol 0.2 ledger in a
> Google Doc. Nothing here is supported, and the protocol is unchanged. All data in the pilot was synthetic.
>
> **Not planned.** On 2026-12-21 the maintainer decided not to build shared-document ledgers and closed
> [#96](../../issues/96). A ledger stays a GitHub issue. Older plans that list the feature are kept as they were agreed.

## In short

A ledger can be written to a Google Doc and exported again without losing a word. But a plain Google Doc cannot tell
you when each entry was added, or who added it, and the protocol requires both. So the first approach, one block per
entry, does not pass gate 1 as written. A second trial, with each entry as a comment on the document, did much
better: see [trial B](#trial-b-comments-as-entries).

## What was tried

- **Date:** 2026-12-16.
- **Who:** Claude Code (claude-opus-5-5), working through the maintainer's Google Drive and Docs connection. The
  maintainer did no setup. The plan and its revisions are on [#96](../../issues/96).
- **Data:** the first 18 of the 19 entries in part 1 of the [reference ledger](reference-ledger.md), with their
  Source URI and Time removed. The 19th, the STATUS that rotates the ledger to part 2, was left out because it points
  outside part 1.

The run had four steps:

1. Append each entry to a new document as its own block, one `documents.batchUpdate` call per entry. Each call carries
   `requiredRevisionId`, so a write is refused if the document changed since the writer last read it.
2. Read the document's Drive revisions.
3. Export the document as Markdown (`text/markdown`) and as HTML.
4. Edit an earlier entry on a copy of the document.

## Findings

| Question | Result |
|---|---|
| Does the content survive? | **Yes, after conversion.** The export matches the source line for line once it is converted (see the next section), and then passes `cya-check entries --exported --protocol 0.2` |
| Does the raw export pass? | **No.** Google's Markdown export uses `*` bullets, escapes `#` and `:` (`example/app\#12`, `https\://`), and writes nested sub-items (an assertion's Level and Evidence) as numbered items. The checker rejects all three |
| Does each entry get its own time from the platform? | **No.** The 18 separate writes appear in Drive as one revision with one time. The Time field cannot come from the platform |
| Is the author of each entry recorded? | **No.** Every revision names the document's owner. A write by an agent through the owner's connection cannot be told apart from the owner's own |
| Does each entry get a stable link? | **Mostly.** The API offers no way to create a bookmark, but every heading has an ID (`#heading=h.…`). All 18 IDs were unchanged after the document was copied and an earlier entry was edited. Stability while later entries are appended was not measured separately |
| Is an edit to an earlier entry visible? | **Partly.** The edit made a new revision, with its own time and editor. The connection cannot download an older revision, so the change itself could not be shown through it. The version-history screen in Docs was not checked |
| Does the re-read guard work? | **Yes.** A write with an out-of-date `requiredRevisionId` was refused, and nothing was written |

## The conversion that made the export pass

On top of adding Source URI and Time to each entry, three changes, each line by line:

1. A `* ` bullet at the start of a line becomes `- `.
2. A numbered sub-item under an assertion (`   1. **Level:**`) becomes a `- ` item.
3. A backslash before punctuation is removed (`\#` becomes `#`).

## Limitations

- **Time and author are the blockers.** Protocol 0.2 takes Time and Source URI from the storage, not from the agent.
  Plain blocks in a Doc cannot supply a time per entry, so they cannot meet that rule without a change to the
  protocol, which this pilot does not propose.
- **The writer's access is broad.** An agent writing through the owner's connection can edit or delete any part of
  the document, not only append. Nothing in the platform enforces append-only.
- **One run, one account.** The results come from a single run on a personal Google account. Revision merging may
  behave differently with other accounts, other timings or longer documents.
- **Not run:** the `lifecycle` comparison, because the pilot's times are not the reference ledger's times; and a second,
  repeat run.

## Trial B: comments as entries

The same day, the trial was repeated with each entry as one comment on the document instead of a block. A comment
carries its own server time, author and ID, which blocks do not.

The connection offers no way to create a comment, so the three comments were added through the Docs page in the
maintainer's browser. They were read back through the Docs connection (`documents.get` with comments included). The
data was the first three entries of the same reference ledger: three claims, the third superseding the second. Comments are
plain text, so each entry was posted as its Markdown source.

| Question | Result |
|---|---|
| Does the content survive? | **Yes, unchanged.** Each comment reads back byte for byte as posted, with no conversion. The ledger rebuilt from the comments passes `cya-check entries --exported --protocol 0.2` |
| Does each entry get its own time from the platform? | **Yes.** Each comment has its own `createTime`, to the millisecond, set by Google |
| Is the author of each entry recorded? | **Yes, as the account that posted it.** Here that was the owner's account for every comment, because all three were posted from the owner's browser. Whether an agent with its own Google account shows up separately was not tested |
| Does each entry get a stable link? | **Probably.** Each comment has an ID, and the comment menu offers "Get link to this comment". The Source URI used was the document link with `?disco=<comment ID>`. Opening those links was not checked |
| Is an edit to an earlier entry visible? | **Partly.** Editing the first comment changed its text in place, and its `updateTime` moved past its `createTime`. So an edit is detectable, but the original text was not available through the connection |
| Can an agent write entries through an API? | **Not through this connection.** Creating comments needs the Drive API's comments endpoint or the Docs page. Not tested |

Not tested in trial B: deleting a comment, replies, resolved comments, and more than three entries.

## What the two trials suggest

Comments fit the protocol far better than blocks. They give per-entry time and author from the platform and keep the
text exact. The remaining gaps are the same kind GitHub comments have (an edit is flagged, not kept), plus two open
questions: posting from a separate agent account, and a writer that creates comments through the API. The full results
are on [#96](../../issues/96).
