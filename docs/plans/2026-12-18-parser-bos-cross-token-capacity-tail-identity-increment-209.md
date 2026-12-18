# Increment 209 — BOS cross-token capacity-tail identity

## Goal

Exercise BOS object-table aliases with different starting offsets and capacities, including references stored only in a capacity tail and repeated sequence reachability through nested `[]any` payloads.

## Findings

- The pre-scan visits the full capacity of every BOS object table and every reachable `[]any` slice.
- Region coalescing merges overlapping views; cloning later reconstructs each view using its own len/cap bounds.
- Existing tests cover overlapping views, transitive overlap, nested payload cycles, and non-nil empty tables, but the cross-token BOS cycle test does not yet combine different full-slice capacity limits with a cycle edge that exists only in a capacity tail and a repeated nested path.

## Scope

- Add regression coverage to the existing parser/parser_test.go only.
- Build BOS views over one backing array with explicit full-slice expressions so their start offsets, lengths, and capacities differ.
- Place a sequence reference in a slot reachable only through one view's capacity tail; also reach the same sequence through nested `[]any` paths from multiple tokens.
- Assert alias offsets, per-view len/cap, cloned graph identity, and source detachment.
- Change production code only if a concrete failing case demonstrates a defect.

## Checklist

- [x] Inspect object-table discovery, overlap coalescing, and per-view reconstruction.
- [x] Archive the increment plan before implementation.
- [x] Add cross-token capacity-tail and nested repeated-sequence regression test.
- [ ] Update development status and log.
- [ ] Run gofmt and focused/full Go tests if available; never claim unexecuted tests passed.
- [x] Inspect CI and record diagnostics.

## Implementation notes

- Added `TestNewPreservesCrossTokenBOSCapacityTailIdentity` to the existing parser test file.
- The test uses two BOS object-table views with different starts, lengths, and capacities; the first view reaches a target sequence only through its capacity tail, while nested payload paths in another token reach that same sequence repeatedly.
- Assertions cover per-view len/cap, shared backing element identity, repeated sequence identity, cycle closure, and source detachment.
- No production change was made because the reviewed discovery and clone paths already cover full-capacity traversal and shared sequence registration.

## CI diagnostics

- Go CI Run `50320380632` (#1768), Job `155221373343`, and Runner Diagnostic Run `50320380602` (#1382), Job `155221372321`, completed with failure.
- The Jobs API returned `steps: null` and `logs_url: null` for both jobs, so no step-level failure or test output was available.
- Local `gofmt` and Go tests were not executed; test status remains unverified.

## Completion criteria

Different BOS views preserve their exact cloned capacity windows over shared backing storage; references in capacity-only slots are cloned and shared through nested token payloads; source mutations do not affect the snapshot.
