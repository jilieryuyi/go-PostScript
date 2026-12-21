# Increment 1901 — Three-level nested error propagation and partial results

## Goal
Specify and regress nested Execute failure propagation across three independent contexts, including the observable operand state left by the deepest failure.

## Scope
- Reuse the existing `vm/vm_test.go`.
- Run outer, middle, and inner interpreters over one operator registry but independent execution contexts.
- Have the innermost execution push a completed operand and then return a sentinel operator error.
- Propagate the error through middle and outer callbacks using wrapped errors.
- Verify `errors.Is` reaches the original sentinel, the completed inner operand remains local, enclosing operand stacks remain unchanged, and all execution resources are restored.

## Implementation
- [x] Added `TestExecuteThreeLevelNestedErrorPropagationPreservesPartialResults`.
- [x] Reused existing VM test file; no production code change or additional test file.
- [ ] gofmt and focused VM regression test.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and failure remediation.

## Progress
- Implementation: 100%.
- Validation: pending; no local Go execution is claimed.
- Source commit: `81ce1d09d33a9be17b66e4f9afbc0a46f08e0cc1`.
