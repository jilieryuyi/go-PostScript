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
- [x] Record validation honestly: no runnable Go checkout/command output was available; gofmt and focused/full Go tests remain unverified.
- [x] Inspect CI: Go CI Run 50323091200 / Job 155230800793 and Runner Diagnostic Run 50323091058 / Job 155230799076 completed with failure; Jobs API returned null logs URLs and null step details.

## Completion criteria

Partially overlapping object-table views preserve their relative offsets and capacities in the detached snapshot, share the same cloned records where ranges overlap, and never mutate caller-owned storage through the snapshot.
