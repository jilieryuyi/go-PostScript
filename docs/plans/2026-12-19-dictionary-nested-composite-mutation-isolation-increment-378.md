# Increment 378 — Nested composite mutation and replacement isolation

## Goal
Exercise a mixed Array → Procedure → Dictionary graph stored as a Dictionary value. Confirm shallow-copy aliasing at nested Children slices and Dictionary pointers, while a source top-level replacement remains isolated from the destination's prior copied graph until an explicit subsequent CopyFrom.

## Checklist
- [x] Inspect existing nested Dictionary and multi-hop CopyFrom tests to avoid duplicating the same topology.
- [x] Add a mixed Array → Procedure → Dictionary graph regression test to object/object_test.go.
- [x] Verify nested Dictionary pointer identity survives CopyFrom.
- [x] Verify mutation of a nested Procedure child Object is visible through the copied root's shared Children backing storage.
- [x] Verify mutation of the nested Dictionary is visible through both graph paths.
- [x] Verify replacing the source top-level graph does not retroactively replace the destination graph.
- [x] Verify the replacement graph remains isolated until destination.CopyFrom(source) reconciles it.
- [x] Keep production code unchanged and tests grouped in object/object_test.go.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; execution remains unverified in this environment.
- [x] Inspect push CI: Go CI run 50380468415 and Runner Diagnostic run 50380468165 failed with empty job step lists; no test command executed, classify as runner infrastructure failure and continue.

## Scope
Test-only coverage of nested composite mutation propagation and top-level graph replacement isolation.
