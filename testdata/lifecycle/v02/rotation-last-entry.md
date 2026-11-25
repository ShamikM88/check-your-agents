# 0.2 fixture: a rotation carry-over cites the task's last entry (D5)

### CLAIM · example/app#30 · CG (example-model-3)

- **Entry ID:** CG-20261112T090000Z
- **Task ID:** example/app#30
- **Type:** CLAIM
- **Actor:** CG, model example-model-3 (self-declared)
- **Scope:** a synthetic change: `src/a.go`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-319
- **Time:** 2026-11-12T09:00:00Z

### STATUS · example/app#30 · CG (example-model-3)

- **Entry ID:** CG-20261112T090500Z
- **Task ID:** example/app#30
- **Type:** STATUS
- **Actor:** CG, model example-model-3 (self-declared)
- **Cites:** CG-20261112T090000Z
- **Note:** the draft is up for review.
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-320
- **Time:** 2026-11-12T09:05:00Z

### STATUS · ledger:rotation-fixture · PM (a person)

- **Entry ID:** PM-20261112T093000Z
- **Task ID:** ledger:rotation-fixture
- **Type:** STATUS
- **Actor:** PM, a person
- **Note:** rotation. One task is still open and is carried over: example/app#30.
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-321
- **Time:** 2026-11-12T09:30:00Z

### STATUS · example/app#30 · CG (example-model-3)

- **Entry ID:** CG-20261112T093500Z
- **Task ID:** example/app#30
- **Type:** STATUS
- **Actor:** CG, model example-model-3 (self-declared)
- **Cites:** CG-20261112T090500Z
- **Note:** carried over from part 1.
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-322
- **Time:** 2026-11-12T09:35:00Z

