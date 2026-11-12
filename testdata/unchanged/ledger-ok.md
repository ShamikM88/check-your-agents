# Exported ledger fixture (unchanged entries)

### CLAIM · example/app#40 · PX (example-model-4)

- **Entry ID:** PX-20261112T090000Z
- **Task ID:** example/app#40
- **Type:** CLAIM
- **Actor:** PX, model example-model-4 (self-declared)
- **Scope:** add a changelog template: `CHANGELOG.md`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/example/sandbox/issues/9#issuecomment-301
- **Time:** 2026-11-12T09:00:00Z

### STATUS · example/app#40 · PX (example-model-4)

- **Entry ID:** PX-20261112T090500Z
- **Task ID:** example/app#40
- **Type:** STATUS
- **Actor:** PX, model example-model-4 (self-declared)
- **Cites:** PX-20261112T090000Z
- **Note:** the template draft is up for review. Not blocked.
- **Source URI:** https://github.com/example/sandbox/issues/9#issuecomment-302
- **Time:** 2026-11-12T09:05:00Z

### OUTCOME · example/app#40 · PX (example-model-4)

- **Entry ID:** PX-20261112T093000Z
- **Task ID:** example/app#40
- **Type:** OUTCOME
- **Actor:** PX, model example-model-4 (self-declared)
- **Cites:** PX-20261112T090000Z
- **Head commit:** e4f5a6b
- **Result:** completed
- **Source URI:** https://github.com/example/sandbox/issues/9#issuecomment-303
- **Time:** 2026-11-12T09:30:00Z

**Assertions**

1. `CHANGELOG.md` exists at e4f5a6b.
   - **Level:** evidenced
   - **Evidence:** CI run for e4f5a6b
