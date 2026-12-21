# Increment 1898 — Callback error restores caller execution stack

## Goal
Cover the ordinary callback-error path when Execute begins with a caller-owned ExecutionStack attached to the context.

## Scope
- Reuse `vm/vm_test.go`.
- Attach a caller stack containing a sentinel before Execute.
- Return a sentinel error from a registered operator while pending work remains.
- Verify error identity, caller stack identity/content restoration, interpreter execution storage cleanup, guard release, and interpreter reuse.

## Implementation
- [x] Added `TestExecuteOperatorErrorRestoresCallerExecutionStack` to the existing VM test file.
- [x] No production code change or additional test file.
- [ ] gofmt and focused VM regression tests.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and failure remediation.

## Progress
- Implementation: 100%.
- Validation: pending; no local Go execution is claimed.
- Source commit: `b2bca12697452316cfcb228d073818d58a60f4ba`.
