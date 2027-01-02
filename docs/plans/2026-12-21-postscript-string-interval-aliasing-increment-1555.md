# Increment 1555 — String interval aliasing and zero-length mutation

## Goal
Validate PostScript string `getinterval` views when used as sources or destinations of `putinterval`, with special attention to overlapping shared storage and empty intervals.

## Scope
- Forward and backward overlapping `putinterval` operations through `getinterval` views.
- Exact-end zero-length `putinterval` acceptance and stack behavior.
- Keep related operator tests in existing `vm/vm_test.go`; do not add test files.

## Acceptance
- [ ] Both overlap directions use source-snapshot semantics.
- [ ] Exact-end empty interval succeeds without changing destination bytes.
- [ ] Invalid empty-interval start fails without consuming operands or mutating storage.
- [ ] Hosted CI is inspected; failures are investigated and recorded.

## Progress
- 0% — plan recorded; implementation not started.
