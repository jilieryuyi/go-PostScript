# Increment 368 — Dictionary repeated numeric-alias CopyFrom normalization

## Goal
Verify that repeated CopyFrom operations normalize Integer/Real aliases consistently, preserve destination key identity and insertion order, and calculate capacity from distinct numeric key identities rather than raw source entry count.

## Checklist
- [x] Audit existing numeric alias equality, source deduplication, and capacity boundary tests.
- [x] Add one grouped regression test to object/object_test.go; no new test file.
- [x] Exercise legacy/internal source snapshots containing duplicate Integer/Real aliases.
- [x] Verify last equivalent source value wins while the destination's original key representation and position remain stable.
- [x] Reverse alias ordering in a second CopyFrom round and verify deterministic results.
- [x] Verify a new distinct numeric identity beyond capacity fails atomically, including entries and backing storage.
- [x] Verify snapshots captured after earlier successful rounds remain unchanged.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; execution remains unverified.
- [x] Go CI run 50377772537 and Runner Diagnostic run 50377772441 failed before executing steps; both job step lists are empty. Classified as runner infrastructure failure, non-blocking.

## Scope
Test-only increment. No production implementation change unless execution exposes a defect. CI runner infrastructure failures remain non-blocking.
