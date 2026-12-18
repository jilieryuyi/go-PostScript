# Increment 217 — Parser overlapping BOS object regions

## Goal

Protect snapshot behavior when distinct BinaryObjectSequence.Objects slice headers expose partially overlapping capacity ranges over one caller-owned object backing array.

## Scope

- Add one regression test to the existing `parser/parser_test.go`.
- Use two views with different starting offsets and capacities, where the second view extends beyond the first.
- Verify len/cap preservation, shared clone addresses for overlapping records, independent clone storage from the caller, and detached nested mutable payloads.
- Change production code only if a reproducible defect is found.

## Checklist

- [x] Review object-region discovery, sorting, overlap coalescing, and clone slice reconstruction.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestNewPreservesOverlappingBOSObjectSliceRegions` to existing `parser/parser_test.go`; covers offset views with partial overlap, len/cap, shared clone addresses, nested `[]byte` isolation, and source-storage isolation.
- [x] Update development plan, status, and log.
- [ ] Run gofmt and Go tests if an executable checkout is available; otherwise mark unverified.
- [ ] Inspect CI diagnostics without allowing CI failure to block the next increment.

## Completion criteria

Partially overlapping object-table views preserve their relative offsets and capacities in the detached snapshot, share the same cloned records where ranges overlap, and never mutate caller-owned storage through the snapshot.
