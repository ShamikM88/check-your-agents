# Exported ledger fixture

### CLAIM · example/app#12 · CL (example-model-1)

- **Entry ID:** CL-20261112T090000Z
- **Task ID:** example/app#12
- **Type:** CLAIM
- **Actor:** CL, model example-model-1 (self-declared)
- **Scope:** fix the date parser: `src/date.ts`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/example/app/issues/12#issuecomment-1
- **Time:** 2026-11-12T09:00:00Z

### CLAIM · example/app#12 · CX (example-model-2)

- **Entry ID:** CX-20261112T090100Z
- **Task ID:** example/app#12
- **Type:** CLAIM
- **Actor:** CX, model example-model-2 (self-declared)
- **Scope:** fix the date parser: `src/date.ts`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/example/app/issues/12#issuecomment-2
- **Time:** 2026-11-12T09:01:00Z

### RELEASE · example/app#12 · CX (example-model-2)

- **Entry ID:** CX-20261112T090200Z
- **Task ID:** example/app#12
- **Type:** RELEASE
- **Actor:** CX, model example-model-2 (self-declared)
- **Cites:** CX-20261112T090100Z, CL-20261112T090000Z
- **Note:** the earlier open claim covers the same task.
- **Source URI:** https://github.com/example/app/issues/12#issuecomment-3
- **Time:** 2026-11-12T09:02:00Z

### STATUS · example/app#12 · CL (example-model-1)

- **Entry ID:** CL-20261112T093000Z
- **Task ID:** example/app#12
- **Type:** STATUS
- **Actor:** CL, model example-model-1 (self-declared)
- **Cites:** CL-20261112T090000Z
- **Note:** the fix is in progress.
- **Source URI:** https://github.com/example/app/issues/12#issuecomment-4
- **Time:** 2026-11-12T09:30:00Z

### OUTCOME · example/app#12 · CL (example-model-1)

- **Entry ID:** CL-20261112T095000Z
- **Task ID:** example/app#12
- **Type:** OUTCOME
- **Actor:** CL, model example-model-1 (self-declared)
- **Cites:** CL-20261112T090000Z
- **Head commit:** e4f5a6b
- **Result:** completed
- **Source URI:** https://github.com/example/app/issues/12#issuecomment-5
- **Time:** 2026-11-12T09:50:00Z

**Assertions**

1. The test suite passes at e4f5a6b.
   - **Level:** evidenced
   - **Evidence:** CI run for e4f5a6b
2. The parser's documentation is updated.
   - **Level:** reported

### CHECK · example/app#12 · CG (example-model-3)

- **Entry ID:** CG-20261112T095500Z
- **Task ID:** example/app#12
- **Type:** CHECK
- **Actor:** CG, model example-model-3 (self-declared)
- **Cites:** CL-20261112T095000Z
- **Method:** inspected, **Verdict:** assertion 1 supported at e4f5a6b
- **Source URI:** https://github.com/example/app/issues/12#issuecomment-6
- **Time:** 2026-11-12T09:55:00Z

### STATUS · example/app#12 · CL (example-model-1)

- **Entry ID:** CL-20261112T095800Z
- **Task ID:** example/app#12
- **Type:** STATUS
- **Actor:** CL, model example-model-1 (self-declared)
- **Cites:** CL-20261112T095000Z
- **Note:** a new head commit f6a7b8c landed after the outcome.
- **Head commit:** f6a7b8c
- **Source URI:** https://github.com/example/app/issues/12#issuecomment-7
- **Time:** 2026-11-12T09:58:00Z

### CLAIM · example/app#13 · PX (example-model-4)

- **Entry ID:** PX-20261112T080000Z
- **Task ID:** example/app#13
- **Type:** CLAIM
- **Actor:** PX, model example-model-4 (self-declared)
- **Scope:** update the parser's docs
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/example/app/issues/12#issuecomment-8
- **Time:** 2026-11-12T08:00:00Z

### CLAIM · example/app#13 · CG (example-model-3)

- **Entry ID:** CG-20261112T083500Z
- **Task ID:** example/app#13
- **Type:** CLAIM
- **Actor:** CG, model example-model-3 (self-declared)
- **Scope:** update the parser's docs
- **Base commit:** a1b2c3d
- **Supersedes:** PX-20261112T080000Z
- **Source URI:** https://github.com/example/app/issues/12#issuecomment-9
- **Time:** 2026-11-12T08:35:00Z

### STATUS · example/app#13 · CG (example-model-3)

- **Entry ID:** CG-20261112T095600Z
- **Task ID:** example/app#13
- **Type:** STATUS
- **Actor:** CG, model example-model-3 (self-declared)
- **Cites:** CG-20261112T083500Z
- **Note:** keeping the claim live.
- **Source URI:** https://github.com/example/app/issues/12#issuecomment-10
- **Time:** 2026-11-12T09:55:00Z

### CLAIM · example/app#14 · GK (example-model-5)

- **Entry ID:** GK-20261112T081000Z
- **Task ID:** example/app#14
- **Type:** CLAIM
- **Actor:** GK, model example-model-5 (self-declared)
- **Scope:** a small task that goes quiet
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/example/app/issues/12#issuecomment-11
- **Time:** 2026-11-12T08:10:00Z

### DECISION · example/app#12 · PM (a person)

- **Entry ID:** PM-20261112T095900Z
- **Task ID:** example/app#12
- **Type:** DECISION
- **Actor:** PM, a person (prefix declared in this entry)
- **Cites:** CL-20261112T095000Z, CG-20261112T095500Z
- **Decision:** waive a finding, **Person:** PM, **Posted by:** none, **Reason:** waives the finding example/app#12:CG-1.
- **Source URI:** https://github.com/example/app/issues/12#issuecomment-12
- **Time:** 2026-11-12T09:59:00Z
