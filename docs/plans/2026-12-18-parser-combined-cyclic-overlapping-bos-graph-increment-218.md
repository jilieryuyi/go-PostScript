# Increment 218 — Combined cyclic and overlapping BOS graph

## Goal

Exercise the interaction between BOS sequence cycles, partially overlapping object-table views, and nested self-referential mutable slices in one Parser snapshot.

## Scope

- Add one focused regression test to the existing `parser/parser_test.go`.
- Construct two BOS sequences A and B whose object slices partially overlap.
- Make object records form an A -> B -> A cycle.
- Place a self-referential `[]any` payload and nested `[]byte` in an object record inside the shared region.
- Verify clone pointer identity, overlap address identity, nested slice cycle closure, nested byte detachment, and caller-owned storage isolation.
- Change production code only if the combined graph reveals a reproducible defect.

## Checklist

- [x] Review clone preparation traversal and clone-time seen/populated ordering for sequence, object, and nested slice regions.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestNewPreservesCombinedCyclicOverlappingBOSGraph` to existing `parser/parser_test.go`; covers A ↔ B sequence cycle, overlapping object-table offsets, nested self-referential `[]any`, shared nested `[]byte`, and source isolation.
- [x] Update development plan, status, and log.
- [ ] Run gofmt and Go tests if a runnable checkout is available; otherwise mark unverified.
- [ ] Inspect CI diagnostics; CI failure must not block later increments.

## Completion criteria

The snapshot preserves the A <-> B cycle and overlapping object-table storage, closes nested slice self-references within the snapshot, detaches nested mutable bytes and object records from caller storage, and does not recurse indefinitely.
