# Increment 1897 — Callback panic restores caller execution stack

## Goal
Cover the Execute cleanup boundary when a caller-owned ExecutionStack is already attached to the context and an operator callback panics.

## Scope
- Reuse the existing `vm/vm_test.go`.
- Attach a caller stack containing a sentinel before Execute.
- Schedule pending work after the panicking operator so deferred cleanup has execution references to clear.
- Verify callback panic is returned with context, caller stack identity and contents are restored, interpreter-owned execution storage is cleared, the guard is released, and the interpreter remains reusable.

## Implementation
- [x] Added `TestExecuteCallbackPanicRestoresCallerExecutionStack` in `vm/vm_test.go`.
- [x] No production code change and no additional test file.
- [ ] gofmt and focused VM regression test.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and failure remediation.

## Progress
- Implementation: 100%.
- Validation: pending; no local Go execution is claimed.
- Source commit: `79808c176401d9da996a6a7ae00d515be15f76db`.
