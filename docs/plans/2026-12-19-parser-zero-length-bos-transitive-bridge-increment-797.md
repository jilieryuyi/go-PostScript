# Increment 797 — Zero-length BOS view as a transitive overlap bridge

- [x] Inspect existing zero-length slice, transitive object-table overlap, and cyclic BOS graph tests.
- [x] Identify a focused gap: a zero-length BOS object-table view with non-zero capacity is the *middle bridge* joining two otherwise separate object-table views into one transitive region, while the bridged records form a three-sequence cycle.
- [ ] Archive this plan and mark the increment pending in roadmap/status before implementation.
- [ ] Add a bounded fuzz target to existing `parser/parser_test.go`; no new test file.
- [ ] Vary root discovery order across all six permutations.
- [ ] Verify zero-length view shape and capacity-tail access, transitive backing identity, and A→B→C→A cycle preservation.
- [ ] Verify nested shared `[]any` and byte payloads are detached and remain local to each Parser snapshot.
- [ ] Verify mutations through the zero-length view's resliced capacity are visible through both neighboring views but not through source or another Parser.
- [ ] Run gofmt, focused fuzzing, parser/full tests, race, and vet when available; never mark unexecuted checks passed.
- [ ] Record CI result; CI failures do not block development.
- [ ] Mark implementation and validation separately in plan and status.

## Test organization
Append the target beside BOS snapshot/overlapping-view fuzz tests in `parser/parser_test.go`. No new test file.

## Scope
Test-only increment unless a reproducible production defect is exposed.