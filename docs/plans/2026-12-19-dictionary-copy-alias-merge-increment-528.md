# Increment 528 — dictionary copy aliasing and merge boundaries

## Goal
Close remaining dictionary `copy` edge cases at the VM boundary: source and destination aliases referring to the same dictionary, full-capacity destinations whose source keys all replace existing entries, deterministic insertion order, and failure atomicity at the exact capacity boundary.

## Inspection findings
- `operatorCopy` dispatches dictionary copies to `Dictionary.CopyFrom` and only consumes operands after a successful call.
- `Dictionary.CopyFrom` checks destination writability and source readability before its self-copy no-op; otherwise it builds a candidate merged entry slice and commits only after capacity validation.
- Existing VM tests already cover the full access permission matrix, nested reference identity, and a capacity-overflow failure. This increment focuses on self-aliasing and exact-capacity merge behavior rather than duplicating those tests.

## Checklist
- [x] Test `copy` when source and destination are two operands referencing the same dictionary; assert no mutation, stable entry order, and the expected single destination result.
- [x] Test a full destination where every source key overlaps an existing key; assert copy succeeds without requiring extra capacity and preserves destination insertion order.
- [x] Test a full destination where one source key is new; assert failure preserves entries, order, and exact operand references/order.
- [x] Verify a successful merge replaces overlapping values while retaining destination-only entries and appending no new keys when all keys overlap.
- [x] Keep tests in existing `vm/vm_test.go`; do not create new test files.
- [ ] Run gofmt, targeted VM tests, and full Go tests if an executable Go environment is available; do not claim unrun tests passed.
- [x] Check CI and record actual status; CI failures do not block later increments.
- [x] Update development plan index, status, and log.

## Validation policy
Only commands actually executed may be marked passed. Record unavailable local execution and CI diagnostics explicitly; neither blocks continued development.

## Implementation and validation
- Added `TestDictionaryCopyAliasAndExactCapacityMergeBoundaries` to the existing `vm/vm_test.go`.
- Same-dictionary aliases: verifies self-copy leaves entry contents and insertion order unchanged and returns one destination reference.
- Exact-capacity replacement-only merge: verifies all source keys replace existing entries without capacity growth, destination-only values are replaced as expected, and original key order is retained.
- Over-capacity merge: verifies a new source key beyond destination capacity fails atomically, preserving entries, order, operand identities/order, and old values.
- No production code changes and no new test files.
- Local gofmt, `go test ./vm`, and `go test ./...` were not executed through this environment; no pass is claimed.
- Go CI Run `50417858026` and Runner Diagnostic Run `50417858029` both failed for test commit `d1c2216ac16dceeaca9f16608ea1ffdcced7fd57`. Both jobs exposed empty step lists; fetching job logs returned `BlobNotFound`, so root cause remains unknown. CI failure does not block further work.
