# 0.2 fixture: what a CHECK covers (D7)

### CLAIM · example/app#56 · CL (example-model-1)

- **Entry ID:** CL-20261112T090000Z
- **Task ID:** example/app#56
- **Type:** CLAIM
- **Actor:** CL, model example-model-1 (self-declared)
- **Scope:** a synthetic change: `src/a.go`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-314
- **Time:** 2026-11-12T09:00:00Z

### STATUS · example/app#56 · CL (example-model-1)

- **Entry ID:** CL-20261112T093000Z
- **Task ID:** example/app#56
- **Type:** STATUS
- **Actor:** CL, model example-model-1 (self-declared)
- **Cites:** CL-20261112T090000Z
- **Note:** halfway.

**Assertions**

1. The tests pass at e4f5a6b.
   - **Level:** evidenced
   - **Evidence:** CI run for e4f5a6b
2. The docs are updated.
   - **Level:** reported
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-315
- **Time:** 2026-11-12T09:30:00Z

### OUTCOME · example/app#56 · CL (example-model-1)

- **Entry ID:** CL-20261112T100000Z
- **Task ID:** example/app#56
- **Type:** OUTCOME
- **Actor:** CL, model example-model-1 (self-declared)
- **Cites:** CL-20261112T090000Z
- **Head commit:** e4f5a6b
- **Result:** completed

**Assertions**

1. The tests pass at e4f5a6b.
   - **Level:** evidenced
   - **Evidence:** CI run for e4f5a6b
2. The docs are updated.
   - **Level:** reported
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-316
- **Time:** 2026-11-12T10:00:00Z

### CHECK · example/app#56 · CG (example-model-3)

- **Entry ID:** CG-20261112T110000Z
- **Task ID:** example/app#56
- **Type:** CHECK
- **Actor:** CG, model example-model-3 (self-declared)
- **Cites:** CL-20261112T100000Z, CL-20261112T093000Z
- **Method:** inspected, **Verdict:** supported
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-317
- **Time:** 2026-11-12T11:00:00Z

### CHECK · example/app#56 · CG (example-model-3)

- **Entry ID:** CG-20261112T110100Z
- **Task ID:** example/app#56
- **Type:** CHECK
- **Actor:** CG, model example-model-3 (self-declared)
- **Cites:** CL-20261112T100000Z, CL-20261112T093000Z
- **Method:** inspected, **Verdict:** contradicted
- **Covers:** assertion 2 of CL-20261112T100000Z
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-318
- **Time:** 2026-11-12T11:01:00Z

