# Increment 534 — dictionary put capacity and replacement atomicity

## Goal
Strengthen VM-level regression coverage for dictionary `put` at capacity boundaries. Confirm that replacing an existing key succeeds even when the dictionary is full, while inserting a new key fails atomically. Reuse existing coverage for store-capacity failure, where stack overflow, and load lookup failure rather than duplicating tests.

## Inspection findings
- `object.Dictionary.Put` validates writability and key shape, searches for an existing key before checking capacity, and preserves insertion order when replacing.
- `operatorPut` delegates dictionary mutation to `Dictionary.Put` and consumes operands only after successful mutation.
- Existing tests already cover store failure in a full current dictionary, where result-stack overflow, and load lookup failure.
- Existing dictionary operator tests cover basic put/undef and ReadOnly mutation failures, but do not clearly pin the full-capacity replacement-vs-new-key distinction at VM operator level.

## Checklist
- [x] Verify put replaces an existing key in a full dictionary and retains key order and length.
- [x] Verify put rejects a new key in a full dictionary, preserving all dictionary entries/order and all operands.
- [x] Verify a failed new-key put does not affect subsequent replacement of an existing key.
- [x] Keep tests in existing vm/vm_test.go; no new test files.
- [x] Reuse existing store, where, and load atomicity tests; do not duplicate them.
- [ ] Run gofmt, go test ./vm, and go test ./... if available; do not claim unrun tests passed.
- [ ] Check CI and archive actual run IDs/results; CI failures do not block further increments.
- [ ] Update development plan index, status, and log.

## Validation policy
Only commands actually executed may be marked passed. Record unavailable local execution and CI diagnostics explicitly.

## Implementation and validation
- Added `TestDictionaryPutCapacityReplacementAndFailureAreAtomic` to existing `vm/vm_test.go`.
- A full dictionary accepts replacement of an existing key while preserving insertion order and length.
- A full dictionary rejects a new key; the failure preserves all operands and dictionary entries/order.
- A subsequent existing-key replacement succeeds, proving the failed insertion did not corrupt dictionary state.
- Reused existing tests for store capacity failure, where overflow, and load lookup failure; no duplicates added.
- No production changes and no new test files.
- Local gofmt, `go test ./vm`, and `go test ./...` were not executed through this environment; no pass is claimed.
- Go CI Run `50419882499` and Runner Diagnostic Run `50419882509` both completed with failure; their jobs exposed empty step lists, so root cause remains unavailable.
