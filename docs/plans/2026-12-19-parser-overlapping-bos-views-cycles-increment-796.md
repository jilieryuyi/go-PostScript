# Increment 796 — Overlapping BOS object-table views with cross-sequence cycles

- [x] Inspect existing overlapping object-table, transitive region, cyclic graph, and root-order tests.
- [x] Select uncovered combination: fuzz the *same backing object table* exposed through two partially overlapping BOS slice views, with cross-sequence cycles and nested byte/any payload aliases; vary token discovery order.
- [ ] Archive plan and update roadmap/status before implementation.
- [x] Add bounded fuzz coverage beside existing BOS clone graph tests in `parser/parser_test.go`; no new test file.
- [x] Vary overlapping view start/length/capacity while keeping a valid shared backing range.
- [x] Verify overlap identity and cross-sequence cyclic edges are preserved for both token orders.
- [x] Verify byte-slice and `[]any` subgraphs remain shared inside each snapshot and detached across Parser instances.
- [x] Mutate cloned object-table and payload aliases; verify propagation only within the snapshot.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when available; never mark unexecuted checks passed.
- [x] Record CI result; CI failures do not block development.
- [x] Mark implementation complete and validation pending separately separately in plan and status.

## Test organization
Append the fuzz target to existing `parser/parser_test.go` beside BOS graph snapshot tests. No new test file.

## Scope
Test-only increment unless a reproducible production defect is exposed.
## Implementation outcome
- Added `FuzzParserOverlappingBOSObjectViewsPreserveCrossCycles` to existing `parser/parser_test.go`; no new test file.
- Exercises two BOS sequences whose object-table slices overlap and expose shared capacity-tail entries, with cross-sequence cycles.
- Verifies overlap identity, shared capacity-tail `[]any`, overlapping byte-slice views, source detachment, root-order variation, and mutation isolation across Parser snapshots.
- No production code changes.
- Local validation unavailable: Go 1.23.2 is installed, but cloning the repository failed because the environment cannot resolve github.com. Therefore gofmt, fuzz execution, parser/full tests, race, and vet were not run; no pass claimed.
- CI: Go CI and Runner Diagnostic runs both completed with failure for implementation commit `7e7bc8b1d7c24ec7c9691ef0dba70849d02c56fb`. Job step lists were empty and log download returned BlobNotFound; root cause unavailable. CI failure does not block development.
