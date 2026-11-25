# 0.2 fixture: a suffixed Entry ID is a whole ID (D11)

### CLAIM · example/app#55 · CL (example-model-1)

- **Entry ID:** CL-20261112T090000Z
- **Task ID:** example/app#55
- **Type:** CLAIM
- **Actor:** CL, model example-model-1 (self-declared)
- **Scope:** a synthetic change: `src/a.go`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-311
- **Time:** 2026-11-12T09:00:00Z

### CLAIM · example/app#55 · CL (example-model-1)

- **Entry ID:** CL-20261112T090000Z-2
- **Task ID:** example/app#55
- **Type:** CLAIM
- **Actor:** CL, model example-model-1 (self-declared)
- **Scope:** a synthetic change: `src/a.go`
- **Base commit:** a1b2c3d
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-312
- **Time:** 2026-11-12T09:00:30Z

### RELEASE · example/app#55 · CL (example-model-1)

- **Entry ID:** CL-20261112T091000Z
- **Task ID:** example/app#55
- **Type:** RELEASE
- **Actor:** CL, model example-model-1 (self-declared)
- **Cites:** CL-20261112T090000Z-2
- **Note:** the second claim was posted by mistake.
- **Source URI:** https://github.com/example/app/issues/50#issuecomment-313
- **Time:** 2026-11-12T09:10:00Z

