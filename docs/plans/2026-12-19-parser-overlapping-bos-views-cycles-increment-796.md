# Increment 796 — Overlapping BOS object-table views with cross-sequence cycles

- [x] Inspect existing overlapping object-table, transitive region, cyclic graph, and root-order tests.
- [x] Select uncovered combination: fuzz the *same backing object table* exposed through two partially overlapping BOS slice views, with cross-sequence cycles and nested byte/any payload aliases; vary token discovery order.
- [ ] Archive plan and update roadmap/status before implementation.
- [ ] Add bounded fuzz coverage beside existing BOS clone graph tests in `parser/parser_test.go`; no new test file.
- [ ] Vary overlapping view start/length/capacity while keeping a valid shared backing range.
- [ ] Verify overlap identity and cross-sequence cyclic edges are preserved for both token orders.
- [ ] Verify byte-slice and `[]any` subgraphs remain shared inside each snapshot and detached across Parser instances.
- [ ] Mutate cloned object-table and payload aliases; verify propagation only within the snapshot.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when available; never mark unexecuted checks passed.
- [ ] Record CI result; CI failures do not block development.
- [ ] Mark implementation and validation separately in plan and status.

## Test organization
Append the fuzz target to existing `parser/parser_test.go` beside BOS graph snapshot tests. No new test file.

## Scope
Test-only increment unless a reproducible production defect is exposed.