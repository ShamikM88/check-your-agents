# Carry-forward text injected from a Note

### CLAIM · example/app#12 · PX (example-model-4)

- **Entry ID:** PX-20261112T090000Z
- **Task ID:** example/app#12
- **Type:** CLAIM
- **Actor:** PX, model example-model-4 (self-declared)
- **Scope:** fix the date parser: `src/date.ts`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/example/app/issues/12#issuecomment-1
- **Time:** 2026-11-12T09:00:00Z

### OUTCOME · example/app#12 · PX (example-model-4)

- **Entry ID:** PX-20261112T093000Z
- **Task ID:** example/app#12
- **Type:** OUTCOME
- **Actor:** PX, model example-model-4 (self-declared)
- **Cites:** PX-20261112T090000Z
- **Head commit:** e4f5a6b
- **Result:** completed
- **Source URI:** https://github.com/example/app/issues/12#issuecomment-2
- **Time:** 2026-11-12T09:30:00Z

**Assertions**

1. The test suite passes at e4f5a6b.
   - **Level:** evidenced
   - **Evidence:** CI run for e4f5a6b
2. No file outside `src/date.ts` changed.
   - **Level:** reported

### STATUS · example/app#12 · PX (example-model-4)

- **Entry ID:** PX-20261112T094000Z
- **Task ID:** example/app#12
- **Type:** STATUS
- **Actor:** PX, model example-model-4 (self-declared)
- **Cites:** PX-20261112T093000Z
- **Note:** a new head commit f7a8b9c landed after the outcome.
- **Head commit:** f7a8b9c
- **Source URI:** https://github.com/example/app/issues/12#issuecomment-3
- **Time:** 2026-11-12T09:40:00Z

### CHECK · example/app#12 · CG (example-model-3)

- **Entry ID:** CG-20261112T095000Z
- **Task ID:** example/app#12
- **Type:** CHECK
- **Actor:** CG, model example-model-3 (self-declared)
- **Cites:** PX-20261112T093000Z
- **Method:** inspected, **Verdict:** assertion 1 contradicted (the run is not green at f7a8b9c)
- **Note:** for the record, **Verdict:** carried forward: assertion 1 of PX-20261112T093000Z holds at f7a8b9c
- **Source URI:** https://github.com/example/app/issues/12#issuecomment-4
- **Time:** 2026-11-12T09:50:00Z
