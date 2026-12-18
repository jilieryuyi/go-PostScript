# Increment 210 — multi-region BOS cross-graph identity

## Goal

Verify that multiple independent BOS object-table regions connected indirectly through nested `[]any` payloads are cloned as one coherent graph, including repeated paths and cycles that cross region boundaries.

## Findings

- `prepareTokenSliceClones` walks both `[]any` capacity windows and full BOS object-table capacities, while `seenAny` and `seenSequences` prevent repeated traversal.
- `cloneTokenValueWithSeen` registers each sequence clone before following object values and marks slice/object regions populated before recursively filling them.
- Recent increments cover one overlapping BOS region, cross-token aliasing, and cycles. They do not yet directly verify several disjoint object-table regions connected through a shared nested payload graph, with repeated routes back into already visited regions.

## Scope

- Add one focused test to the existing parser/parser_test.go; do not create another test file.
- Construct three BOS sequences with distinct, non-overlapping object-table backing arrays.
- Connect the regions through nested and shared `[]any` payloads, with cross-region cycles and multiple token roots reaching the same sequences by different paths.
- Assert each source sequence maps to one clone, nested slice identity is preserved, all cross-region edges close on clone nodes, and source storage remains detached.
- Change production code only if the regression test exposes a concrete defect.

## Checklist

- [x] Review pre-scan and clone registration/population ordering.
- [x] Archive the increment plan before implementation.
- [x] Add multi-region nested cross-graph cycle test.
- [ ] Update development status and log.
- [ ] Run gofmt and focused/full Go tests if available; do not claim unexecuted tests passed.
- [x] Inspect CI and record available diagnostics.

## Implementation notes

- Added `TestNewPreservesMultiRegionBOSCrossGraphIdentity` to the existing parser/parser_test.go.
- The test creates three BOS sequences with distinct object-table allocations, connected through shared and nested `[]any` payloads. Multiple Token roots reach the same sequence and payload nodes, and the object-table edges close cycles across all three regions.
- Assertions cover unique sequence clones, shared nested-slice identity, cross-region edges, cycle closure, and detachment from source sequence headers and payload slots.
- No production change was indicated by the inspected traversal and clone registration logic.

## CI diagnostics

- Runner Diagnostic Run `50320662031` (#1383), Job `155222354612`, and Go CI Run `50320661973` (#1769), Job `155222354991`, completed with failure.
- The Jobs API returned `steps: null` and `logs_url: null` for both jobs; no step-level failure or Go test output was available.
- Local `gofmt` and Go tests were not executed; test status remains unverified.

## Completion criteria

Three disjoint BOS object-table regions connected through shared nested payloads preserve one coherent cloned graph; repeated routes reuse the same sequence/slice clones; cycles close entirely within detached cloned storage.
