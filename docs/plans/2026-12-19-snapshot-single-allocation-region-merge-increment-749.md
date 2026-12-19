# Increment 749 — single-allocation merging for overlapping snapshot regions

- [ ] Audit the current sorted interval merge for `[]any`, `[]byte`, and `[]lexer.BinaryObject`.
- [ ] Replace incremental region expansion (reallocating and recopying the merged prefix) with group-boundary discovery followed by one final region allocation.
- [ ] Copy each source interval only for the portion not already covered by the merged prefix.
- [ ] Preserve pointer ordering, alignment, capacities, source alias topology, and nested payload traversal.
- [ ] Add sliding-window overlap benchmarks with full-slice expressions that cap each view to two elements; include 512 and 2048 views.
- [ ] Retain existing overlap, transitive overlap, adjacency, cycle, and newly-merged-tail regression tests.
- [ ] Keep all Parser tests/benchmarks in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, focused tests, `go test ./parser`, `go test ./...`, race, vet, and `-benchmem` when a runnable Go environment is available. Do not claim unexecuted checks passed.
- [ ] Review CI independently; CI failures do not block further work.

## Completion
- Status: planned / in progress.
- Runtime verification: pending.
- Branch: `main`.
