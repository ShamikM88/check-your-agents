# Exported ledger fixture (a CHECK contradicts an assertion)

### CLAIM · example/app#20 · PX (example-model-4)

- **Entry ID:** PX-20261112T090000Z
- **Task ID:** example/app#20
- **Type:** CLAIM
- **Actor:** PX, model example-model-4 (self-declared)
- **Scope:** fix the locale import: `src/locale.ts`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/example/app/issues/20#issuecomment-101
- **Time:** 2026-11-12T09:00:00Z

### OUTCOME · example/app#20 · PX (example-model-4)

- **Entry ID:** PX-20261112T093000Z
- **Task ID:** example/app#20
- **Type:** OUTCOME
- **Actor:** PX, model example-model-4 (self-declared)
- **Cites:** PX-20261112T090000Z
- **Head commit:** e4f5a6b
- **Result:** completed
- **Source URI:** https://github.com/example/app/issues/20#issuecomment-102
- **Time:** 2026-11-12T09:30:00Z

**Assertions**

1. The test suite passes at e4f5a6b.
   - **Level:** evidenced
   - **Evidence:** CI run for e4f5a6b
2. No file outside `src/locale.ts` changed.
   - **Level:** reported

**Open decisions**

- Accept the fix.

### CHECK · example/app#20 · CX (example-model-2)

- **Entry ID:** CX-20261112T094000Z
- **Task ID:** example/app#20
- **Type:** CHECK
- **Actor:** CX, model example-model-2 (self-declared)
- **Cites:** PX-20261112T093000Z
- **Method:** reproduced, **Verdict:** assertion 2 contradicted: `git diff --stat a1b2c3d e4f5a6b` (exit 0) also lists `src/date.ts`
- **Source URI:** https://github.com/example/app/issues/20#issuecomment-103
- **Time:** 2026-11-12T09:40:00Z
