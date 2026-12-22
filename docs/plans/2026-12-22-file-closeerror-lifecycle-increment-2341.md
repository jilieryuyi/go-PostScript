# Increment 2341 — CloseError lifecycle visibility

## Goal
Lock down when the cached CloseError becomes observable and ensure it remains stable across idempotent Close.

## Scope
- Reuse existing TestFileClosePreservesNestedFlushAndCloseErrorCauses in object/object_test.go.
- Assert CloseError is nil before the first Close.
- Assert the joined original causes remain observable after the first Close and after repeated Close.
- No production change unless the regression exposes a defect.

## Acceptance
- [x] Audit CloseError, Close, and existing failure/idempotency tests.
- [x] Added a pre-first-Close assertion to existing TestFileClosePreservesNestedFlushAndCloseErrorCauses.
- [x] Inspected the updated test; reused object/object_test.go and added no test function or file.
- [ ] Run focused test, go test ./object -count=1, and go test ./... -count=1 -v -timeout 10s locally when a Go shell is available; CI ignored.

## Initial audit
- [x] CloseError returns the cached closeErr under File.mu, including after endpoints have been released.
- [x] Existing tests verify joined causes after Close and preservation after repeated Close; concurrent test verifies readers block until the first Close completes.
- [x] Missing assertion: CloseError is nil before the first Close when no terminal close attempt has occurred.
- [ ] Run focused test, go test ./object -count=1, and go test ./... -count=1 -v -timeout 10s locally when a Go shell is available; CI ignored.
- Status: regression and static inspection complete; runtime verification pending (approximately 80%).
