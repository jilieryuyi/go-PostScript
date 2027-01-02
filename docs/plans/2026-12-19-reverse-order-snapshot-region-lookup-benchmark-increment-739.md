# Increment 739 — reverse-order snapshot region lookup benchmark

**Date:** 2026-12-19  
**Branch:** main  
**Status:** Benchmark and plan/status archives committed; runtime measurement pending.

## Audit
The existing many-disjoint-byte-slices benchmark constructs 512 independent payloads and visits them in the same order they are allocated. Snapshot regions are sorted by backing pointer before clone lookup. A reverse-order token stream complements that baseline by making clone traversal oppose region ordering and repeatedly exercise predecessor binary search.

## Scope
Add one sub-benchmark, reverse-order-disjoint-byte-slices-512, inside the existing BenchmarkNewTokenSnapshot in parser/parser_test.go.
- Build 512 independent byte payloads.
- Place them in Token order opposite to fixture construction order.
- Keep fixture construction outside the timed loop.
- Report allocations and repeatedly measure New(tokens).

No production change and no new test file. This benchmark adds a workload; it does not establish a speedup until measured.

## Completion checklist
- [x] Audit existing snapshot benchmark ordering.
- [x] Add reverse-order disjoint byte-slice workload.
- [x] Keep setup outside timed loop and report allocations.
- [x] Keep benchmark in parser/parser_test.go.
- [x] Update DEVELOPMENT_PLAN.md and DEVELOPMENT_STATUS.md.
- [ ] Run gofmt, benchmark compilation, go test ./parser, go test ./..., race, vet, coverage, and go test ./parser -bench BenchmarkNewTokenSnapshot -benchmem.
- [ ] Review CI independently; failure does not block the next increment.

## Validation
The available GitHub operations commit and inspect repository files but do not execute Go commands. No formatting, compilation, test, or benchmark result is claimed.


## CI follow-up
- Go CI #2561 and Runner Diagnostic #2175 failed on benchmark commit b0e9403.
- Both job-log fetches returned BlobNotFound (404), so the failure cause cannot be determined from available evidence.
- No local Go formatting, compilation, tests, or benchmark measurement has been performed in this session.
