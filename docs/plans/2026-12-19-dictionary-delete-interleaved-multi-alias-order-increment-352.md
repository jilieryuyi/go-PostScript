# Increment 352 — Interleaved multi-key numeric alias deletion

## Goal
Validate order and value isolation when several distinct Integer/Real dictionary keys are deleted and reinserted in an interleaved sequence, with nonnumeric sentinels retained.

## Checklist
- [ ] Add one focused test to existing `object/object_test.go`; no new test file.
- [x] Populate a full fixed-capacity dictionary with multiple distinct numeric keys and name sentinels.
- [x] Delete distinct numeric keys through alternate Integer/Real representations in an interleaved order.
- [x] Reinsert deleted identities in a different order and assert exact append order after every transition.
- [x] Verify all surviving and reinserted keys through both numeric representations, and verify sentinel values.
- [x] Verify duplicate alias insertion updates the current entry without changing its position or length.
- [x] Verify capacity remains fixed through the sequence and final full-capacity insertion.
- [ ] Run gofmt, focused tests, and `go test ./...` when an executable environment is available; otherwise record validation as unverified.
- [ ] Append increment status and log without overwriting history.

## Scope
Test-only increment; CI runner/log failures do not block development.
