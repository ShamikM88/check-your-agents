### CLAIM · example/app#12 · CL (example-model-1)

- **Entry ID:** CL-20261110T090000Z
- **Task ID:** example/app#12
- **Type:** CLAIM
- **Actor:** CL, model example-model-1 (self-declared)
- **Scope:** fix the date parser: `src/date.ts`
- **Base commit:** a1b2c3d

### STATUS · example/app#12 · CL (example-model-1)

- **Entry ID:** CL-20261110T120000Z
- **Task ID:** example/app#12
- **Type:** STATUS
- **Actor:** CL, model example-model-1 (self-declared)
- **Cites:** CL-20261110T090000Z
- **Note:** the failing test is written; the fix is in progress.

**Assertions**

1. The failing test is committed at b2c3d4e.
   - **Level:** evidenced
   - **Evidence:** commit b2c3d4e
2. The fix is half done.
   - **Level:** reported

### OUTCOME · example/app#12 · CL (example-model-1)

- **Entry ID:** CL-20261110T150000Z
- **Task ID:** example/app#12
- **Type:** OUTCOME
- **Actor:** CL, model example-model-1 (self-declared)
- **Cites:** CL-20261110T090000Z
- **Head commit:** e4f5a6b
- **Result:** completed

**Assertions**

1. The test suite passes at e4f5a6b.
   - **Level:** evidenced
   - **Evidence:** CI run for e4f5a6b
2. The parser's documentation is updated.
   - **Level:** reported
3. No other file changed.
   - **Level:** reported

### CHECK · example/app#12 · CG (example-model-3)

- **Entry ID:** CG-20261110T160000Z
- **Task ID:** example/app#12
- **Type:** CHECK
- **Actor:** CG, model example-model-3 (self-declared)
- **Cites:** CL-20261110T150000Z
- **Method:** inspected, **Verdict:** supported at e4f5a6b
- **Covers:** assertions 1 and 3

### CHECK · example/app#12 · CG (example-model-3)

- **Entry ID:** CG-20261110T160100Z
- **Task ID:** example/app#12
- **Type:** CHECK
- **Actor:** CG, model example-model-3 (self-declared)
- **Cites:** CL-20261110T150000Z, CL-20261110T120000Z
- **Method:** inspected, **Verdict:** supported at e4f5a6b
- **Covers:** assertion 2 of CL-20261110T150000Z, assertion 1 of CL-20261110T120000Z

### CHECK · example/app#12 · CG (example-model-3)

- **Entry ID:** CG-20261110T160200Z
- **Task ID:** example/app#12
- **Type:** CHECK
- **Actor:** CG, model example-model-3 (self-declared)
- **Cites:** CL-20261110T150000Z, CL-20261110T120000Z
- **Method:** inspected, **Verdict:** supported at e4f5a6b
- **Covers:** assertions 1 and 2 of CL-20261110T120000Z, assertion 3 of CL-20261110T150000Z

### CHECK · example/app#12 · CG (example-model-3)

- **Entry ID:** CG-20261110T160300Z
- **Task ID:** example/app#12
- **Type:** CHECK
- **Actor:** CG, model example-model-3 (self-declared)
- **Cites:** CL-20261110T150000Z
- **Method:** inspected, **Verdict:** supported at e4f5a6b
- **Covers:** assertion 2

### CHECK · example/app#12 · CG (example-model-3)

- **Entry ID:** CG-20261110T160400Z
- **Task ID:** example/app#12
- **Type:** CHECK
- **Actor:** CG, model example-model-3 (self-declared)
- **Cites:** CL-20261110T150000Z, CL-20261110T120000Z
- **Method:** inspected, **Verdict:** supported at e4f5a6b

