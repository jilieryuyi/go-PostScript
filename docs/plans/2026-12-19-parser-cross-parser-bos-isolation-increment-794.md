# Increment 794 — Cross-Parser isolation for shared BOS token graphs

- [x] Inspect existing cross-token BOS graph, cycle, overlapping-slice, and caller-mutation tests to avoid duplicating them.
- [x] Select a narrower uncovered contract: multiple Parser instances constructed from the same token slice containing repeated references to one BOS sequence must receive independent detached graph snapshots, and parsing/mutating one snapshot must not affect another or a later Parser.
- [x] Add bounded fuzz coverage beside existing binary graph tests in `parser/parser_test.go`; no new test file.
- [x] Build two top-level BOS token roots that share the same source sequence pointer and nested array-reference graph.
- [x] Construct multiple Parser instances before mutation; verify each preserves intra-instance sequence identity but has no cross-instance/source aliases.
- [x] Parse one instance, mutate its cloned graph, then verify the other instance and a newly constructed Parser still materialize original values and topology.
- [x] Include malformed graph input: failure in one Parser must not poison a fresh Parser constructed from the unchanged source graph.
- [x] Verify failure atomicity, cursor/depth restoration, and repeated cached errors.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when available; never mark unexecuted checks passed.
- [x] Record CI result; CI failures do not block development.
- [x] Mark implementation complete and validation pending separately separately in plan and status.

## Test organization
Append the fuzz target to `parser/parser_test.go` beside existing cross-token BOS graph tests. No new test file.

## Scope
Test-only increment unless a reproducible production defect is exposed.
## Implementation outcome
- Added `FuzzParserInstancesIsolateSharedBOSGraphs` to existing `parser/parser_test.go`; no new test file.
- Repeated BOS token roots share the cloned sequence pointer within each Parser snapshot, while separate Parser instances and caller-owned data remain detached.
- Parses one snapshot, mutates its private sequence graph, then verifies an already-created sibling Parser and a newly created Parser still observe the original graph/value.
- Covers malformed BOS payload failure atomicity, cursor/depth restoration, cached repeated error, and independent failure in a second Parser.
- No production code changes.
- Runtime validation (gofmt, fuzz execution, parser/full tests, race, vet) remains pending; no pass claimed.
- CI: no push workflow runs were returned for implementation commit `ad5e2874f8d014d8c85d261fa0b7375f1409db9e`; CI outcome unavailable and does not block development.
