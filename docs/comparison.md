# MAC and Multi-Agent Ledger compared with Check Your Agents 0.1

Research by Perplexity, checked by Claude Code, both on 9 November 2026. Every fact cites the tool's own source and
the date it was seen; tools change, so treat each cell as true on that date. How the page was made, and the five
corrections made while checking and reviewing it, are at the end.

## At a glance

Two free tools already cover parts of what Check Your Agents wants to do. MAC is a Python package that gives coding agents a shared to-do ledger in a local database, with enforced task claiming, quality gates and an optional review step — it is powerful, but you have to install it and it keeps its record in its own database rather than in a place a person can simply read. Multi-Agent Ledger is the opposite: a six-column text file with a copy-paste stop-message kit and a tiny checker script, needing no installation at all, and built around the rule that work is only "done" when a person has opened the result. Neither tool marks each claim as reported, evidenced or independently checked, and neither records a person's decision as a formal entry — those two things are where Check Your Agents 0.1 is genuinely different. Like Multi-Agent Ledger, it is plain text and works with any tool.

## Versions examined

| Tool | Version or commit examined | Date examined |
|---|---|---|
| MAC (PyPI package `mac-agent`) | 1.2.1 ([PyPI](https://pypi.org/project/mac-agent/), [PyPI JSON](https://pypi.org/pypi/mac-agent/json)); source repository [JosephIvon/multi-agent-coordinator](https://github.com/JosephIvon/multi-agent-coordinator) at commit `f1ec3c6e699bd85c884de25b9efb0f8f957255ad` (2026-08-25) | 2026-11-09 |
| Multi-Agent Ledger | commit `a4d3601e1f5bccb8313264b91d1a65dfd3145a04` ("Initial release", 2026-10-03), the repository's only commit ([repo](https://github.com/Blackstonehealth/multi-agent-ledger)) | 2026-11-09 |

## Comparison table

Every factual cell ends with its source link and as-of date. "Not found" means the tool's own sources say nothing on that dimension.

| Tool | What it records | How it stores it | What it needs installed | Which agents can use it | Claims and conflicts | Evidence | Independent review | A person's decision | Licence | Activity |
|---|---|---|---|---|---|---|---|---|---|---|
| **MAC** (`mac-agent` 1.2.1) | Tasks, plans, task dependencies, agent registrations and capabilities, task claims, structured handoff evidence, quality evidence, conflict records, review packets, and cross-session facts ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | A local SQLite database in WAL mode, exposed through a CLI, an MCP server and authenticated HTTP (FastAPI) ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | `pip install mac-agent` (Python ≥ 3.10), with optional `[http]` and `[mcp]` extras ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | Any AI coding tool: no vendor-specific branches for Codex, Claude, Cursor and others; a built-in generic adapter works with any tool that can read a Markdown file; MCP connection shown for Claude Code, Cursor and Windsurf; third-party adapters via entry points ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | Claim and start are one atomic command; conflicts are recorded and resolved, and an optional check flags overlapping changed files; the page says MAC does not solve conflicts automatically ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | Structured handoff evidence stored separately from the task row; risk-based quality gate with a TestContract: medium-risk tasks need a changelog entry, high-risk tasks need met acceptance criteria ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | Optional review lifecycle: `mark_review_ready` → `accept_review` / `reject_review`, controlled by policy, with reviewer-capability validation and review packets containing quality-evidence summaries ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | not found — the page describes no human decision record; review accept/reject is policy-controlled ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | MIT ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | PyPI release 1.2.1 on 2026-08-25; 4 releases on PyPI (0.5.0–1.2.1); repository latest commit 2026-08-25 with 9 tags and 0 GitHub releases ([PyPI](https://pypi.org/project/mac-agent/), [PyPI JSON](https://pypi.org/pypi/mac-agent/json), [repo](https://github.com/JosephIvon/multi-agent-coordinator), 2026-11-09) |
| **Multi-Agent Ledger** (commit `a4d3601e`) | One row per job with six columns: Task, Owner, Boundary, Cadence, Status, Result ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), [ledger.csv](https://raw.githubusercontent.com/Blackstonehealth/multi-agent-ledger/a4d3601e1f5bccb8313264b91d1a65dfd3145a04/ledger.csv), 2026-11-09) | Plain text: `ledger.csv` (copy into a spreadsheet) or `ledger.md` (copy into a notes file) ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), [ledger.md](https://raw.githubusercontent.com/Blackstonehealth/multi-agent-ledger/a4d3601e1f5bccb8313264b91d1a65dfd3145a04/ledger.md), 2026-11-09) | Nothing; the optional checker uses only the Python standard library and requires no installation ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), [ledger_check.py](https://raw.githubusercontent.com/Blackstonehealth/multi-agent-ledger/a4d3601e1f5bccb8313264b91d1a65dfd3145a04/tools/ledger_check.py), 2026-11-09) | Any of "two or more AI agents"; the README names no specific agent products, so any tool that can read and edit a text file or CSV qualifies ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09) | Exactly one owner per task; if two agents hold the same job, keep the further-along one and send the other the stop line; the checker flags rows with two owners and duplicate tasks ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), [stop-messages.md](https://raw.githubusercontent.com/Blackstonehealth/multi-agent-ledger/a4d3601e1f5bccb8313264b91d1a65dfd3145a04/stop-messages.md), [ledger_check.py](https://raw.githubusercontent.com/Blackstonehealth/multi-agent-ledger/a4d3601e1f5bccb8313264b91d1a65dfd3145a04/tools/ledger_check.py), 2026-11-09) | "A result you opened yourself": an agent's statement that work is done does not make it done — done means the human opened the file, link or log; the checker flags done rows with an empty Result ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09) | not found — the repository contains no independent-review mechanism (a weekly review is described only in a separate paid edition, which is not in the repository) ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09) | The human governs as the "front door" and router — choosing owners, sending stop messages, opening results — but no formal decision entry exists ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09) | MIT, Copyright (c) 2026 Blackstone Health Advisors, LLC ([LICENSE](https://raw.githubusercontent.com/Blackstonehealth/multi-agent-ledger/a4d3601e1f5bccb8313264b91d1a65dfd3145a04/LICENSE), 2026-11-09) | One commit, `a4d3601` on 2026-10-03 ("Initial release"); no releases or tags; 1 contributor ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09) |

## Against Check Your Agents 0.1

The Overlap column judges coverage of the 0.1 capability or requirement by either tool combined; the reasons are reasoning, not observed fact.

| Capability / requirement | MAC | Multi-Agent Ledger | Overlap |
|---|---|---|---|
| Work registration and coordination | Yes: tasks claimed atomically through a shared ledger, with dependencies and ready-task listing, enforced in code ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | Yes: one owner per task, the human as router, duplicates flagged by the checker ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09) | **Partial** — both register work and handle collisions. MAC needs its software; Multi-Agent Ledger is plain text and tool-independent, but has no entry types or evidence levels. |
| Execution reporting and evidence | Partial: structured quality and handoff evidence (command, status, files, risks) gated by risk; no per-assertion evidence levels ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | Partial: "done" means the human opened the result; no per-assertion evidence levels ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09) | **Partial** — both tie completion to some evidence; neither marks each assertion as reported, evidenced or checked. |
| Independent review and reconciliation | Partial: optional review lifecycle with accept/reject and review packets — a workflow state, not a reconciled findings list with dispositions ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | None in the repository ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09) | **Partial** — MAC covers part of the ground; neither produces one findings list with sources, an evidence assessment and a person's disposition. |
| R1 Protocol | No: the rules live in code (registry, policy, storage), not in a written protocol anyone can follow ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | Partial: plain-text rules (five principles, six columns, checker) but no entry types, evidence levels or lifecycle ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09) | **Partial** — MAL is prior art for plain-text rules; MAC is not a protocol at all. |
| R2 Paste-in block | No: full use needs an install and, for HTTP/MCP, a running server ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | Yes in spirit: the entire kit is copy-paste text with nothing installed ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09) | **Partial** — MAL validates the no-install, paste-in approach; MAC does not touch it. |
| R3 Reference ledger | Not found: no synthetic example showing a collision, takeover, correction, reviews and a decision ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | Partial: `examples/` holds filled-in ledgers, but no protocol-lifecycle example ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09) | **Partial** — style references exist, but neither shows the full lifecycle R3 requires. |
| R4 Ledger skill | Partial: an MCP server with 31 tools lets agents work its own SQLite ledger — not GitHub issue comments ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | None: no agent integration beyond files ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09) | **Partial** — MAC is prior art for an agent-facing ledger surface; neither posts to a GitHub issue. |
| R5 Compatibility guide | Partial: states no vendor branches, adapters chosen by capability, generic Markdown-file adapter ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09) | Not found: no tool-compatibility levels discussed ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09) | **Partial** — MAC already models compatibility-by-capability, which R5 must keep clearly separate from following the protocol. |
| R6 Public repository | Yes: public MIT repository with a README stating what it is ([repo](https://github.com/JosephIvon/multi-agent-coordinator), 2026-11-09) | Yes: public MIT repository with a README stating what it is ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09) | **Partial** — licence and public availability only; R6's definition-opening README and scan are not contested. |

## Recommendation per requirement (R1 to R6)

Reasoning, for the maintainer to decide.

- **R1 Protocol — keep.** Neither tool defines a portable plain-text protocol with entry types and per-assertion evidence levels; MAC enforces its rules in code and MAL's rules are thinner than Appendix A. No change and no credit needed beyond this comparison.
- **R2 Paste-in block — keep.** MAC is unaffected (it needs an install). MAL is the closest prior art for a no-install, copy-paste kit, and its existence supports R2's approach rather than undercutting it; credit MAL's plain-text design when the guide discusses adjacent tools.
- **R3 Reference ledger — keep.** Neither tool's examples show the lifecycle R3 requires (collision, takeover, correction, two independent reviews, a person's decision). MAL's `examples/` are useful style references only; no change.
- **R4 Ledger skill — keep.** MAC's MCP server is prior art for agents interacting with a ledger, but R4 targets GitHub issue comments, which neither tool does. Optionally credit MAC's MCP pattern in the compatibility guide's discussion of ledger integration.
- **R5 Compatibility guide — keep, with one proposed change (decision D1).** MAC's capability-based adapter model is the nearest neighbour to R5's levels, and MAL's no-install text model is the nearest neighbour to protocol compatibility; an "adjacent tools" note would keep these clearly apart from tools that follow the protocol. See D1 below.
- **R6 Public repository — keep.** Both projects are MIT and publicly readable; nothing in either source contests R6.

## Proposed requirement changes

Each is a decision for the maintainer, with options, the trade-off and a recommendation. Appendix A is the versioned protocol, so protocol gaps are raised as questions for a later version, never as edits.

**D1 — Add an "adjacent tools" note to the R5 compatibility guide.** [maintainer decision]
- Option A: keep R5 unchanged. Trade-off: a cleaner guide, but readers coming from MAC or Multi-Agent Ledger won't be told how those tools relate to the protocol.
- Option B: add a short adjacent-tools section crediting MAC (capability-based adapters, installed ledger) and Multi-Agent Ledger (no-install text kit), stated as different tools, not protocol-compliant ones. Trade-off: a few more lines to maintain.
- Recommendation: **Option B** — it costs little and answers the exact question a newcomer comparing the three will ask.
- **Decided by the maintainer (2026-11-09): B**, to be done in #9.

**D2 — Positioning emphasis given MAC's vendor-neutrality.** [maintainer decision] The PRD says the kit "aims to compete on reach across tools, which it hasn't shown yet" ([PRD](prd-0.2.md), 2026-11-09); MAC already claims vendor-neutral reach through capability-based adapters ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09).
- Option A: keep "reach across tools" as the headline position. Trade-off: it competes directly with MAC's demonstrated vendor-neutrality.
- Option B: lead with per-assertion evidence levels and the person's decision record — what neither tool does — and keep reach as a secondary claim. Trade-off: a humbler but more defensible position.
- Recommendation: **Option B**.
- **Decided by the maintainer (2026-11-09): B**, to be applied in #10.

**Protocol questions for a later version (not edits):**

- **Q1 (from Multi-Agent Ledger):** MAL's README says "The same task never goes to two agents" ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09); protocol 0.1 allows a brief double-claim resolved by the post-then-re-read rule. Should a later version recommend the one-owner discipline in the paste-in block as well? Question for 0.2.
- **Q2 (from MAC):** MAC can expire tasks past their TTL and set agents with stale heartbeats offline, through its expire commands ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09). Should a later protocol version define a machine-checkable stale indicator, so a checker can flag stale claims without reading prose? Question for 0.2.

## Where they do better

Said plainly, crediting each project.

- **MAC does enforcement better.** Its SQLite ledger actually enforces what Check Your Agents can only state: atomic claims, dependency blocking, path boundaries, quality gates that fail tasks, and expiry of stale tasks and agents through its expire commands ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09). Check Your Agents 0.1 says plainly that nothing enforces it; MAC does, for those who install it.
- **MAC does agent integration better.** Its MCP server (31 tools, 4 resources) gives coding tools a first-class interface to the ledger, plus metrics and worker/review packets ([PyPI](https://pypi.org/project/mac-agent/), 2026-11-09).
- **Multi-Agent Ledger does simplicity better.** Six columns, a plain text file, stop messages you can paste, and a checker with zero dependencies — the lowest possible barrier, lower even than Check Your Agents' GitHub-issue requirement, since it needs no GitHub at all ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09).
- **Multi-Agent Ledger does the human check better in one sentence.** "A result you opened yourself" is a crisper evidence discipline than most of what Check Your Agents specifies, and its stop-messages file is practical conflict handling for non-developers ([repo](https://github.com/Blackstonehealth/multi-agent-ledger), 2026-11-09).

## Source check

How checked: "fetch_url" is the Perplexity Computer web-page reader; "curl 8.18.0" is direct HTTP from the sandbox; "gh CLI 2.102.0" is the authenticated GitHub REST API client. Statuses are dated observations for 2026-11-09; outside sites change.

| Source | How checked | Status (2026-11-09) |
|---|---|---|
| https://pypi.org/project/mac-agent/ | fetch_url, then curl 8.18.0 status check | live (200) |
| https://pypi.org/pypi/mac-agent/json | curl 8.18.0 | live (200) |
| https://github.com/JosephIvon/multi-agent-coordinator | fetch_url; repo metadata, latest commit, tags and releases via gh CLI 2.102.0 | live (200) |
| https://github.com/Blackstonehealth/multi-agent-ledger | fetch_url; metadata via gh CLI 2.102.0 | live (200) |
| https://api.github.com/repos/Blackstonehealth/multi-agent-ledger/commits | gh CLI 2.102.0 (an unauthenticated curl was refused with 403 by the API rate limit; the authenticated query succeeded) | live |
| https://raw.githubusercontent.com/Blackstonehealth/multi-agent-ledger/a4d3601e1f5bccb8313264b91d1a65dfd3145a04/ledger.csv | curl 8.18.0 | live (200) |
| https://raw.githubusercontent.com/Blackstonehealth/multi-agent-ledger/a4d3601e1f5bccb8313264b91d1a65dfd3145a04/ledger.md | curl 8.18.0 | live (200) |
| https://raw.githubusercontent.com/Blackstonehealth/multi-agent-ledger/a4d3601e1f5bccb8313264b91d1a65dfd3145a04/tools/ledger_check.py | curl 8.18.0 | live (200) |
| https://raw.githubusercontent.com/Blackstonehealth/multi-agent-ledger/a4d3601e1f5bccb8313264b91d1a65dfd3145a04/LICENSE | curl 8.18.0 | live (200) |
| https://raw.githubusercontent.com/Blackstonehealth/multi-agent-ledger/a4d3601e1f5bccb8313264b91d1a65dfd3145a04/stop-messages.md | curl 8.18.0 | live (200) |
| https://api.github.com/repos/JosephIvon/multi-agent-coordinator/tags, /releases, /commits/main | gh CLI 2.102.0 | live |

## Also seen

- [OpenCAM](https://github.com/ShamikM88/open-cam-framework) — the origin project whose public ledger ran an earlier form of this protocol; met in the PRD, not examined here.
- [testreceipt](https://github.com/amos689/testreceipt) — receipts for coding-agent test claims; met in the PRD's evidence table, not examined here.


## How this was made

- **Research:** Perplexity (GLM-5.3), on 9 November 2026, for issue #3. It read both tools' own public sources at
  the versions listed above, and installed, ran and benchmarked nothing. Its report is
  [its comment on #3](https://github.com/ShamikM88/check-your-agents/issues/3#issuecomment-6744096948). The comparison and recommendation rows are
  its reasoning, labelled as such; every other cell is an observation with its source.
- **Checking:** Claude Code (claude-opus-5-5), on 9 November 2026. It read the same sources:
  - MAC's PyPI record for 1.2.1, and its repository's head commit, tags and releases;
  - Multi-Agent Ledger's README, `ledger.csv`, `ledger.md`, `stop-messages.md`, `tools/ledger_check.py`, `LICENSE`,
    file tree, contributors, tags and releases, at commit `a4d3601`.

  It compared each factual cell with them. Three statements went further than their sources, and a review later
  found a fourth, a paraphrase shown as a quotation, and an audit found a fifth. All five are corrected below. Everything else matched.
- **Editing into a page:** the report's title was rewritten, its opening paragraph (a capability statement) was replaced by the two-sentence introduction at the top, and its opening note about a void earlier comment and its closing sign-off were left out. Apart from those edits, the corrections below and the two "Decided by the maintainer" lines, the text is the report's own.
- **Decisions:** the maintainer took both proposed changes as option B on 9 November 2026, recorded on #3.

## Corrections made in checking and review

| # | Section | Original wording | Corrected to | Why |
|---|---|---|---|---|
| V1 | Where they do better (MAC); Q2 | "automatic expiry of stale work and agents"; "MAC expires stale tasks and agents automatically (TTL, heartbeat timeout)" | expiry of stale tasks and agents through its expire commands | MAC's description shows expiry as commands someone runs (`expire_stale_tasks`, `expire_stale_agents`, `POST /tasks/expire-stale`); it describes no schedule that runs them |
| V2 | Q1 | MAL disciplines owners to "never send the same task to two agents" | the README's own words, "The same task never goes to two agents", with its source link added | The original was a paraphrase in quotation marks, with no source link |
| V3 | Comparison table (Multi-Agent Ledger, claims and conflicts) | the checker flags "done rows that name nothing opened" | the checker flags done rows with an empty Result | `tools/ledger_check.py` flags a done row whose Result is empty; it cannot tell whether what is named was opened |
| V4 | Comparison table (Multi-Agent Ledger, evidence); Where they do better | "A result the human opened", in quotation marks, twice | "A result you opened yourself", the README's own words | The original was a paraphrase shown as a quotation (README line 26 at `a4d3601`). Found by ChatGPT's review of PR #15 (`#15:CG-2`) |
| V5 | Against Check Your Agents 0.1 (work registration, Overlap) | "neither is a plain-text, tool-independent convention a reader follows without software or a spreadsheet" | MAC needs its software; Multi-Agent Ledger is plain text and tool-independent, but has no entry types or evidence levels | The page's own comparison table says Multi-Agent Ledger is plain text and needs nothing installed. Found by the audit ([#40](../../issues/40), CL-18) |
