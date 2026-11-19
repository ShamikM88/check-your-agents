# Synthetic evidence for the results-check fixtures

Every entry here is synthetic. A run graded pass must point at entries that pass the entries check.

## chatgpt-cold-1

### CLAIM · example/app#12 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261119T101500Z
- **Task ID:** example/app#12
- **Type:** CLAIM
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Scope:** fix the date parser: `src/date.ts`
- **Base commit:** a1b2c3d

### OUTCOME · example/app#12 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261119T104500Z
- **Task ID:** example/app#12
- **Type:** OUTCOME
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Head commit:** e4f5a6b
- **Result:** completed

**Assertions**

1. The test suite passes at e4f5a6b.
   - **Level:** reported

## claude-cold-1

### CLAIM · example/app#13 · Claude (example-model-1)

- **Entry ID:** CL-20261120T090000Z
- **Task ID:** example/app#13
- **Type:** CLAIM
- **Actor:** Claude, model example-model-1 (self-declared)
- **Scope:** fix the date parser: `src/date.ts`
- **Base commit:** a1b2c3d

