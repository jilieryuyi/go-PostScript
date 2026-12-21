# Increment 1854 — empty shared Flush followed by Write

## Goal
Verify a successful Flush with no staged output preserves the observed EOF contract, and a subsequent shared Write invalidates EOF so the next Flush can publish and drain the new bytes.

## Coverage
- Reuse sharedFlushAppendStream and object/object_test.go.
- Read initial bytes and observe EOF.
- Perform an empty successful Flush and verify EOF remains stable.
- Write new bytes, verify EOF is invalidated, then Flush again.
- Assert the second Flush publishes and drains the new bytes exactly once, leaves no staged/readable data, restores EOF, and keeps the file open.

## Progress
- [x] Add regression for empty Flush -> Write -> Flush on a shared ReadWrite endpoint.
- [x] Assert exact-once stream consumption and final EOF state.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI.

Status: regression coverage committed; validation pending.
