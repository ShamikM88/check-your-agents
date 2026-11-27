# 0.2 fixture: a DECISION close closes the claims it cites (D3)

### CLAIM · example/app#50 · CL (example-model-1)

- **Entry ID:** CL-20261112T090000Z
- **Task ID:** example/app#50
- **Type:** CLAIM
- **Actor:** CL, model example-model-1 (self-declared)
- **Scope:** a synthetic change: `src/a.go`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-301
- **Time:** 2026-11-12T09:00:00Z

### CLAIM · example/app#50 · CX (example-model-2)

- **Entry ID:** CX-20261112T091000Z
- **Task ID:** example/app#50
- **Type:** CLAIM
- **Actor:** CX, model example-model-2 (self-declared)
- **Scope:** a synthetic change: `src/a.go`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-302
- **Time:** 2026-11-12T09:10:00Z

### DECISION · example/app#50 · PM (a person)

- **Entry ID:** PM-20261112T100000Z
- **Task ID:** example/app#50
- **Type:** DECISION
- **Actor:** PM, a person
- **Cites:** CL-20261112T090000Z
- **Decision:** close, **Person:** PM, **Reason:** the holder went silent.
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-303
- **Time:** 2026-11-12T10:00:00Z

