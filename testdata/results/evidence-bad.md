# Synthetic evidence that must not back a pass

## bad-entry

### CLAIM · example/app#12 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261119T101500Z
- **Task ID:** example/app#12
- **Type:** CLAIM
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Scope:** fix the date parser: `src/date.ts`
- **Base commit:** (to be read)

## no-entries

Only prose here: no entry at all.

## other-entry

### CLAIM · example/app#14 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261119T120000Z
- **Task ID:** example/app#14
- **Type:** CLAIM
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Scope:** fix the date parser: `src/date.ts`
- **Base commit:** a1b2c3d

## fenced-info

The entries are wrapped in a fence with an info string. The second one is bad.

````markdown
### CLAIM · example/app#15 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261119T130000Z
- **Task ID:** example/app#15
- **Type:** CLAIM
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Scope:** fix the date parser: `src/date.ts`
- **Base commit:** a1b2c3d

### OUTCOME · example/app#15 · ChatGPT (example-model-3)

- **Entry ID:** CG-20261119T133000Z
- **Task ID:** example/app#15
- **Type:** OUTCOME
- **Actor:** ChatGPT, model example-model-3 (self-declared)
- **Head commit:** TBD
- **Result:** completed

**Assertions**

1. The test suite passes.
   - **Level:** reported
````
