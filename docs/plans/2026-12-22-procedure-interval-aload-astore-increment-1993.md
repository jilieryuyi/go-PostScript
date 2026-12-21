# Increment 1993 — Procedure interval aload/astore

## Scope and audit
Check stack operators against Procedure interval views backed by a shared Procedure Identity. `aload` reads the view, while `astore` mutates its shared backing children when the view remains writable.

## Regression coverage
- `aload` accepts ReadWrite and ReadOnly views; ExecuteOnly and NoAccess views fail without changing the operand stack.
- `aload` stack overflow preserves the full operand stack and parent Procedure children.
- `astore` through a writable view updates parent Procedure children and returns the exact destination view.
- `astore` rejects ReadOnly, ExecuteOnly, and NoAccess views without changing stack or parent children.
- All coverage stays in `vm/vm_test.go`; no production change or new test file.

## Progress
- [x] Audit access and alias behavior for `aload`/`astore`.
- [x] Add access, stack atomicity, overflow, and parent write-through coverage.
- [x] Update plan, status, and log.
- [ ] Local gofmt, focused/full tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Hosted CI terminal result for source SHA `b6f27729f57a0a2cd2ea4493f0be774d7789659f`.

## Validation
No local Go validation was executed. Hosted CI remains pending; no pass is claimed.
