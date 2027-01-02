# Increment 735 — Parser token snapshot benchmarks

**Date:** 2026-12-19  
**Branch:** main  
**Status:** Benchmark coverage committed; measurements pending.

## Audit findings
- Parser already has extensive correctness coverage for mutable payload detachment, shared references, overlapping slice views, cyclic graphs, capacity tails, and root-order independence.
- No Parser benchmarks existed, so the cost of `New` and its snapshot graph traversal could not be compared or measured.
- The next safe optimization step is to establish repeatable allocation/throughput baselines before changing the cloning algorithm.

## Scope
Add `BenchmarkNewTokenSnapshot` to the existing `parser/parser_test.go` with three independent sub-benchmarks:
1. 1,024 scalar tokens.
2. 64 overlapping suffix views into one `[]any` backing array, with mutable byte payloads.
3. 64 token roots sharing one 128-object `BinaryObjectSequence`.

Each benchmark reports allocations and excludes fixture construction from the timed section. No production code changes and no new test file.

## Completion checklist
- [x] Audited existing snapshot tests and confirmed no Parser benchmarks existed.
- [x] Added scalar-token snapshot benchmark.
- [x] Added overlapping mutable-slice graph benchmark.
- [x] Added shared BinaryObjectSequence benchmark.
- [x] Fixture construction is outside the timed region; allocation reporting enabled.
- [ ] Run gofmt and `go test ./parser`.
- [ ] Run `go test ./parser -run '^$' -bench '^BenchmarkNewTokenSnapshot$' -benchmem` to collect baseline metrics.
- [ ] Run broader test, race, vet, and coverage checks when a runnable Go environment is available.
- [ ] Review CI independently; runner failures do not block subsequent work.

## Validation
GitHub repository operations do not execute Go code. Benchmark compilation and measurements have not been run; no pass or performance claim is made.
