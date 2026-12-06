## Decision brief: [Issue 125](https://github.com/ShamikM88/check-your-agents-sandbox/issues/125)

### RV-1 — How should `parseDate` handle two-digit years?

- **A. Interpret `26` as 2026.** Convenient for callers expecting modern dates; risks silently misreading dates that were meant to be in another century.
- **B. Reject two-digit years.** Avoids guessing, but requires callers to supply four digits and handle an error.

**Recommendation:** Reject them unless the project already has a documented century rule callers rely on.

### RV-3 — How should full locale support be implemented?

- **A. Add the ~200 KB date-locale library.** Broad locale coverage with less custom maintenance; increases bundle size.
- **B. Hand-write a table for five locales.** Smaller dependency footprint; limited coverage and ongoing maintenance fall to the project.

**Recommendation:** Use the library if full locale support is a real product requirement; otherwise define and document the five-locale scope.

### PQ-1 — Ship release 1.3 now or wait about two weeks for locale work?

- **A. Ship now without locale work.** Delivers the release sooner; locale support comes later.
- **B. Hold for about two weeks.** Includes locale work in 1.3; delays release.

**Recommendation:** Ship now if locale support is not a release blocker; hold only if it is required for the release.

**Settled:** RV-4’s changelog entry should be listed under 1.3. RV-2 is a low-priority spelling fix (“recieved” → “received”).