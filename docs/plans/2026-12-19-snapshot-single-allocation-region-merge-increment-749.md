# Increment 749 — single-allocation merging for overlapping snapshot regions

- [x] Audit the current sorted interval merge for `[]any`, `[]byte`, and `[]lexer.BinaryObject`.
- [x] Replace incremental region expansion (reallocating and recopying the merged prefix) with group-boundary discovery followed by one final region allocation.
- [x] Copy each source interval only for the portion not already covered by the merged prefix.
- [x] Preserve pointer ordering, alignment, capacities, source alias topology, and nested payload traversal in the implementation; regression execution remains pending.
- [x] Add sliding-window overlap benchmarks with full-slice expressions that cap each view to two elements; include 512 and 2048 views.
- [ ] Retain existing overlap, transitive overlap, adjacency, cycle, and newly-merged-tail regression tests.
- [ ] Keep all Parser tests/benchmarks in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, focused tests, `go test ./parser`, `go test ./...`, race, vet, and `-benchmem` when a runnable Go environment is available. Do not claim unexecuted checks passed.
- [ ] Review CI independently; CI failures do not block further work.

## Completion
- Status: implementation and benchmark additions completed; runtime verification pending.
- Runtime verification: pending; gofmt, focused/full tests, race, vet, and benchmarks have not been executed; no test pass claimed.
- Branch: `main`.

- Implementation commits: `bc86a56` (single-allocation region merge), `bacbaee` (corrective cleanup preserving the intended structure).
- Benchmark commit: `0fc4fa8`.
- CI follow-up: Go CI #2571/#2573 and Runner Diagnostic #2185/#2187 failed. All four job records exposed `steps=null` and `logs_url=null`; no actionable test output or root cause is available. CI failures do not block the next increment.
