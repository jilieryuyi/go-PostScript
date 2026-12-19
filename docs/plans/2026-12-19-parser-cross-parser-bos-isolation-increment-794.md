# Increment 794 — Cross-Parser isolation for shared BOS token graphs

- [x] Inspect existing cross-token BOS graph, cycle, overlapping-slice, and caller-mutation tests to avoid duplicating them.
- [x] Select a narrower uncovered contract: multiple Parser instances constructed from the same token slice containing repeated references to one BOS sequence must receive independent detached graph snapshots, and parsing/mutating one snapshot must not affect another or a later Parser.
- [ ] Add bounded fuzz coverage beside existing binary graph tests in `parser/parser_test.go`; no new test file.
- [ ] Build two top-level BOS token roots that share the same source sequence pointer and nested array-reference graph.
- [ ] Construct multiple Parser instances before mutation; verify each preserves intra-instance sequence identity but has no cross-instance/source aliases.
- [ ] Parse one instance, mutate its cloned graph, then verify the other instance and a newly constructed Parser still materialize original values and topology.
- [ ] Include malformed graph input: failure in one Parser must not poison a fresh Parser constructed from the unchanged source graph.
- [ ] Verify failure atomicity, cursor/depth restoration, and repeated cached errors.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when available; never mark unexecuted checks passed.
- [ ] Record CI result; CI failures do not block development.
- [ ] Mark implementation and validation separately in plan and status.

## Test organization
Append the fuzz target to `parser/parser_test.go` beside existing cross-token BOS graph tests. No new test file.

## Scope
Test-only increment unless a reproducible production defect is exposed.