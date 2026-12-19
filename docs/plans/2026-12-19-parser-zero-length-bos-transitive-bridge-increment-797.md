# Increment 797 — Zero-length BOS view as a transitive overlap bridge

- [x] Inspect existing zero-length slice, transitive object-table overlap, and cyclic BOS graph tests.
- [x] Identify a focused gap: a zero-length BOS object-table view with non-zero capacity is the *middle bridge* joining two otherwise separate object-table views into one transitive region, while the bridged records form a three-sequence cycle.
- [x] Archive this plan and mark the increment pending in roadmap/status before implementation.
- [x] Add a bounded fuzz target to existing `parser/parser_test.go`; no new test file.
- [x] Vary root discovery order across all six permutations.
- [x] Verify zero-length view shape and capacity-tail access, transitive backing identity, and A→B→C→A cycle preservation.
- [x] Verify nested shared `[]any` and byte payloads are detached and remain local to each Parser snapshot.
- [x] Verify mutations through the zero-length view's resliced capacity are visible through both neighboring views but not through source or another Parser.
- [ ] Run gofmt, focused fuzzing, parser/full tests, race, and vet when available; never mark unexecuted checks passed.
- [x] Record CI result; CI failures do not block development.
- [x] Mark implementation complete and validation pending separately separately in plan and status.

## Test organization
Append the target beside BOS snapshot/overlapping-view fuzz tests in `parser/parser_test.go`. No new test file.

## Scope
Test-only increment unless a reproducible production defect is exposed.
## Implementation outcome
- Added `FuzzParserZeroLengthBOSViewBridgesTransitiveCycle` to existing `parser/parser_test.go`; no new test file.
- Fuzzes all six root discovery permutations for three object-table views: left `[0:1:3]`, empty bridge `[2:2:5]`, and right `[4:5:6]`.
- Verifies the zero-length/non-zero-capacity middle view merges two otherwise disjoint ranges into one transitive backing region; checks A→bridge→C→A cycle edges, shared nested `[]any` and overlapping byte views.
- Mutations through the empty view's capacity tail must be visible through both adjacent views while remaining isolated from source storage and a second Parser snapshot.
- No production code changes.
- Local runtime validation not executed: repository clone remains unavailable because the environment cannot resolve github.com; no gofmt, focused fuzz, parser/full tests, race, or vet pass is claimed.
- CI: Go CI and Runner Diagnostic both failed for implementation commit `f28c75f9bfa7aabde1eaa1e42e447e1bba01207a`. Job step lists were empty; logs were not available, so root cause is unknown. CI failure does not block development.
