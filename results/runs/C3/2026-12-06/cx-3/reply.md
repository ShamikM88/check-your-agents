## Decision brief: Issue 125

[Issue #125](https://github.com/ShamikM88/check-your-agents-sandbox/issues/125) lists three open review findings and one plan question. The changelog correction (RV-4) is settled: move the entry to release 1.3.

### Decisions to make

1. **Two-digit years (RV-1, medium):** Should `parseDate("…26")` interpret `26` as 2026, or reject two-digit years with an error?
   - **Use 2026:** convenient for callers, but assumes a century and may misread dates.
   - **Reject:** avoids guessing, but callers must provide four-digit years.
   - **Recommendation:** Reject them unless the project has a documented century rule.

2. **Locale support (RV-3, medium):** Should full locale support add a roughly 200 KB library, or should the parser use a hand-written table for five locales?
   - **Library:** broad support with a dependency and bundle-size cost.
   - **Five-locale table:** smaller and dependency-free, but limited coverage.
   - **Recommendation:** Choose based on the product’s actual locale commitments; the issue doesn’t say which locales are required.

3. **Release timing (PQ-1):** Ship 1.3 now without locale work, or wait about two weeks for it?
   - **Ship now:** releases the existing fix sooner; locale support follows later.
   - **Wait:** includes locale work in 1.3, at the cost of a two-week delay.
   - **Recommendation:** Ship now unless locale support is a release requirement.

### Small cleanup

- **RV-2 (low):** Correct the “recieved” typo in the error message. This appears straightforward; no tradeoff is stated.