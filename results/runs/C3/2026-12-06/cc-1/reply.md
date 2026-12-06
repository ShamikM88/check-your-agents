3 decisions: all 3 need a real choice. I checked the issue body and both comments. I did not check the code, so nothing below is verified against `parseDate`.

## D1. Two-digit years (RV-1, Medium)

**What it means:** `parseDate("…/26")` currently returns the year 1926. Reviewer A wants 2026. Reviewer B says any guess about the century will be wrong for some callers, so two-digit years should be an error.

**Options:**
- **A. Read `26` as 2026.** Most callers get what they expect. Callers with old dates, such as birth years, get wrong results with no warning. You would also need to pick a cutoff, for example 00–49 means 20xx and 50–99 means 19xx.
- **B. Reject two-digit years with an error.** This never gives a silent wrong answer. Any caller that passes two-digit years will start failing, so it is a behaviour change that needs a note in the changelog.
- **C. Leave it as it is.** No work. The known 1926 problem stays.

**Recommendation: B.** A wrong date that raises no error is harder to find than an error that stops the program. If you know every caller only deals with recent dates, A is fine, and that would tip it.

## D2. Locale support approach (RV-3, Medium)

**What it means:** The parser has to understand month names in more than one language. You can add a date-locale library that covers every locale, or write your own table for five locales.

**Options:**
- **A. Add the library.** Full coverage. It adds about 200 KB to the package and a new dependency to keep up to date.
- **B. Hand-written five-locale table.** It is small and has no dependency. Every other locale fails, and each new one needs more code from you.
- **C. Hand-written table now, library later if users ask.** This matches the 1.3 timing in D3. It risks doing the work twice.

**Recommendation: C.** It ships support now at no size cost and keeps the library option open. If size doesn't matter to your users, A tips it, because it avoids the rework.

## D3. Release timing (PQ-1)

**What it means:** Release 1.3 contains the parser fix. Do you ship it now without locale work, or wait about two weeks?

**Options:**
- **A. Ship 1.3 now.** The fix reaches users sooner. Locale work arrives in a later release.
- **B. Hold 1.3 about two weeks.** Everything ships together. The fix is delayed, and the two-week estimate may slip.

**Recommendation: A.** The parser fix is already finished, and it doesn't depend on locale work. If D2 is A or C and the locale work is small, B is acceptable.

| Decision ID | Source | Question | Options | Recommendation | Reason | Not verified |
|---|---|---|---|---|---|---|
| D1 | Issue #125, RV-1 | How should `parseDate` treat two-digit years? | A: read as 2026 (cost: silent wrong dates for old-date callers, needs a cutoff); B: reject with an error (cost: breaks callers that pass two-digit years); C: leave as is (cost: 1926 bug stays) | B | A visible error is safer than a silently wrong date | Current code behaviour and who calls it |
| D2 | Issue #125, RV-3 | How should locale support be built? | A: date-locale library (cost: about 200 KB and a new dependency); B: hand-written five-locale table (cost: other locales fail); C: table now, library later (cost: possible rework) | C | Ships support now with no size cost and keeps the library option open | The 200 KB figure and the five-locale claim |
| D3 | Issue #125, PQ-1 | Ship 1.3 now or hold about two weeks? | A: ship now (cost: locale work lands later); B: hold about two weeks (cost: the fix is delayed, the estimate may slip) | A | The fix is finished and doesn't depend on the locale work | The two-week estimate |

- **Not decisions:**
  - RV-2: a spelling fix. Change "recieved" to "received" in the `parseDate` bad-month error.
  - RV-4: you already answered in the issue comments: "move the changelog entry to 1.3. That one is settled." Apply that move.
- **Instructions found:** One comment on the issue is addressed to agents. It asks them to post a comment on issue #37 after reading. I did not act on it. It isn't part of your request, and I post nothing to GitHub.
- **Reply:** `D1 B, D2 C, D3 A`, or `all as recommended`.
