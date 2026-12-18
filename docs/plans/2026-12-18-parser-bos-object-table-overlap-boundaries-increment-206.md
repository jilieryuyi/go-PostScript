# Increment 206 — BOS object-table overlap boundaries

## Goal

Strengthen regression coverage for the object-table backing-region merger added in Increment 205, focusing on transitive overlap and non-overlap boundaries.

## Findings

- The current implementation sorts object-table views by backing address and merges intersecting capacity ranges.
- Existing regression coverage proves a two-view overlap, but does not directly lock down transitive overlap across three distinct sequence pointers or the non-merging behavior of adjacent/disjoint object-table regions.
- Nested payload aliasing should be checked together with object-table region identity so a shared payload reachable from multiple object records remains one detached clone.

## Scope

- Add focused tests to the existing parser/parser_test.go; do not add another test file.
- Verify three sequence views whose ranges overlap transitively retain one cloned backing region and correct offsets.
- Verify adjacent and disjoint object-table allocations remain independent.
- Verify nested mutable payload shared by multiple object records remains one detached clone.
- Repair the misplaced test documentation comment discovered during review.
- Change production code only if the new tests expose a concrete defect.

## Checklist

- [x] Review object-table region discovery and clone population.
- [x] Archive plan before implementation.
- [x] Add transitive-overlap BOS test.
- [x] Add adjacent/disjoint BOS isolation test.
- [x] Add nested shared-payload identity test.
- [x] Repair test comments.
- [ ] Update development status and log.
- [ ] Run gofmt and Go tests if the environment permits; do not claim unexecuted tests passed.
- [ ] Inspect CI and record actionable diagnostics.

## Verification status

- Added transitive three-view overlap coverage, adjacent/disjoint isolation coverage, and shared nested-payload identity coverage in the existing Parser test file.
- Corrected the misplaced mutual-sequence test documentation comment.
- Production code was not changed because review and regression coverage did not establish a production defect in the region merger.
- Go formatting and tests have not been executed in this environment; no pass is claimed.

## Completion criteria

The tests prove overlapping views preserve exact cloned offsets and payload identity while adjacent/disjoint regions remain independent and detached from source storage.
