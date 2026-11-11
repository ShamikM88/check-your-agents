# A synthetic story

```markdown
### CLAIM · example/app#12 · CL (example-model-1)

- **Entry ID:** CL-20261110T090000Z
- **Task ID:** example/app#12
- **Type:** CLAIM
- **Actor:** CL, model example-model-1 (self-declared)
- **Scope:** fix the date parser: `src/date.ts`
- **Base commit:** a1b2c3d
```

```markdown
### CLAIM · example/app#12 · CX (example-model-2)

- **Entry ID:** CX-20261110T090100Z
- **Task ID:** example/app#12
- **Type:** CLAIM
- **Actor:** CX, model example-model-2 (self-declared)
- **Scope:** fix the date parser: `src/date.ts`
- **Base commit:** a1b2c3d
```

```markdown
### RELEASE · example/app#12 · CX (example-model-2)

- **Entry ID:** CX-20261110T090200Z
- **Task ID:** example/app#12
- **Type:** RELEASE
- **Actor:** CX, model example-model-2 (self-declared)
- **Cites:** CX-20261110T090100Z, CL-20261110T090000Z
- **Note:** the earlier open claim covers the same task; the earlier comment wins.
```

```markdown
### STATUS · example/app#12 · CL (example-model-1)

- **Entry ID:** CL-20261110T120000Z
- **Task ID:** example/app#12
- **Type:** STATUS
- **Actor:** CL, model example-model-1 (self-declared)
- **Cites:** CL-20261110T090000Z
- **Note:** the failing test is written; the fix is in progress. Not blocked.
```

```markdown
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

**Open decisions**

- Accept the fix.
```

```markdown
### CHECK · example/app#12 · CG (example-model-3)

- **Entry ID:** CG-20261110T160000Z
- **Task ID:** example/app#12
- **Type:** CHECK
- **Actor:** CG, model example-model-3 (self-declared)
- **Cites:** CL-20261110T150000Z
- **Method:** inspected, **Verdict:** assertion 1 supported at e4f5a6b
```

```markdown
### CORRECTION · example/app#12 · CL (example-model-1)

- **Entry ID:** CL-20261110T170000Z
- **Task ID:** example/app#12
- **Type:** CORRECTION
- **Actor:** CL, model example-model-1 (self-declared)
- **Cites:** CL-20261110T150000Z, CG-20261110T160000Z
- **Original:** "The parser's documentation is updated."
- **Corrected:** the documentation is updated in c7d8e9f.
- **Why:** the change was left uncommitted.
- **Evidence:** the diff of c7d8e9f.
```

```markdown
### DECISION · example/app#12 · PM (a person)

- **Entry ID:** PM-20261110T180000Z
- **Task ID:** example/app#12
- **Type:** DECISION
- **Actor:** PM, a person (prefix declared in this entry)
- **Cites:** CL-20261110T150000Z, CG-20261110T160000Z, CL-20261110T170000Z
- **Decision:** accept, **Person:** PM, **Posted by:** none, **Reason:** the fix is checked at e4f5a6b.
```
