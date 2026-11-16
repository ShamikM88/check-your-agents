# Exported ledger fixture (rotation)

### CLAIM · example/app#30 · CG (example-model-3)

- **Entry ID:** CG-20261112T090000Z
- **Task ID:** example/app#30
- **Type:** CLAIM
- **Actor:** CG, model example-model-3 (self-declared)
- **Scope:** add a changelog template: `CHANGELOG.md`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/example/app/issues/30#issuecomment-201
- **Time:** 2026-11-12T09:00:00Z

### STATUS · example/app#30 · CG (example-model-3)

- **Entry ID:** CG-20261112T090500Z
- **Task ID:** example/app#30
- **Type:** STATUS
- **Actor:** CG, model example-model-3 (self-declared)
- **Cites:** CG-20261112T090000Z
- **Note:** the template draft is up for review. Not blocked.
- **Source URI:** https://github.com/example/app/issues/30#issuecomment-202
- **Time:** 2026-11-12T09:05:00Z

### CLAIM · example/app#31 · CX (example-model-2)

- **Entry ID:** CX-20261112T090100Z
- **Task ID:** example/app#31
- **Type:** CLAIM
- **Actor:** CX, model example-model-2 (self-declared)
- **Scope:** document the changelog template: `docs/changelog.md`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/example/app/issues/30#issuecomment-203
- **Time:** 2026-11-12T09:01:00Z

### OUTCOME · example/app#31 · CX (example-model-2)

- **Entry ID:** CX-20261112T092000Z
- **Task ID:** example/app#31
- **Type:** OUTCOME
- **Actor:** CX, model example-model-2 (self-declared)
- **Cites:** CX-20261112T090100Z
- **Head commit:** d4e5f6a
- **Result:** completed
- **Source URI:** https://github.com/example/app/issues/30#issuecomment-204
- **Time:** 2026-11-12T09:20:00Z

**Assertions**

1. `docs/changelog.md` describes the template at d4e5f6a.
   - **Level:** evidenced
   - **Evidence:** CI run for d4e5f6a

### STATUS · ledger:rotation-fixture · PM (a person)

- **Entry ID:** PM-20261112T093000Z
- **Task ID:** ledger:rotation-fixture
- **Type:** STATUS
- **Actor:** PM, a person
- **Note:** rotation. This ledger takes no new entries; it continues in part 2. One task is still open and is carried over there: example/app#30, whose last entry here is CG-20261112T090500Z.
- **Source URI:** https://github.com/example/app/issues/30#issuecomment-205
- **Time:** 2026-11-12T09:30:00Z

### STATUS · example/app#30 · CG (example-model-3)

- **Entry ID:** CG-20261112T093500Z
- **Task ID:** example/app#30
- **Type:** STATUS
- **Actor:** CG, model example-model-3 (self-declared)
- **Cites:** CG-20261112T090000Z
- **Note:** carry-over from part 1. The claim CG-20261112T090000Z on example/app#30 is still open and still mine; the task ID and the entry ID are unchanged by the move. Work continues.
- **Source URI:** https://github.com/example/app/issues/31#issuecomment-206
- **Time:** 2026-11-12T09:35:00Z
