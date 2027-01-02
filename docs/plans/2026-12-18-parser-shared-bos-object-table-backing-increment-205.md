# Increment 205 — Shared BOS object-table backing snapshot

## Goal

Preserve overlapping backing storage when distinct BinaryObjectSequence values expose overlapping views of the same `[]lexer.BinaryObject` array.

## Findings before implementation

- Parser snapshot cloning uses one graph context for sequence pointers, `[]any`, and `[]byte`.
- The current sequence clone allocates a fresh `Objects` slice per sequence pointer.
- The pre-scan does not register `[]lexer.BinaryObject` views. Therefore distinct sequences that share/overlap object-table backing storage can lose that storage alias relationship in the snapshot.
- This is a concrete snapshot-identity gap, not merely missing test coverage.

## Scope

- Add object-table slice-region discovery and cloning alongside existing slice-region handling.
- Preserve overlap, containment, disjointness, capacity-tail traversal, and recursive sequence references using one clone context.
- Add focused regression coverage to existing `parser/parser_test.go`; do not create a new test file.
- Keep the test table compact and cover two overlapping views with distinct sequence pointers.

## Checklist

- [x] Inspect Parser snapshot preparation and clone traversal.
- [x] Identify per-sequence object-table allocation as the source of lost shared backing identity.
- [x] Archive plan before implementation.
- [x] Implement shared/overlapping `[]lexer.BinaryObject` clone regions.
- [ ] Add regression test in existing Parser test file.
- [x] Update status and development log.
- [ ] Run formatting and tests if execution is available; do not claim unexecuted tests passed.
- [ ] Inspect CI runs and record diagnostics.

## Verification status

- Production snapshot preparation now discovers, merges, and clones overlapping object-table backing regions; recursive payloads are cloned once in the shared graph context.
- Regression test covers overlapping views, caller-storage detachment, mutation visibility through the overlap, and capacity-tail aliasing.
- Go formatting and tests have not been executed in this environment; no pass is claimed.

## Completion criteria

Two distinct cloned sequences whose source object tables overlap must retain the same overlap relationship in the clone, remain detached from caller storage, and preserve graph identity through nested payloads and sequence references.
