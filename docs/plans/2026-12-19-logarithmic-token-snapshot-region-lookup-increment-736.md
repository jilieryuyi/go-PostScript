# Increment 736 — logarithmic Token snapshot region lookup

**Date:** 2026-12-19  
**Branch:** main  
**Status:** Implementation committed; runtime validation pending.

## Audit findings
- Increment 735 introduced snapshot benchmarks, but no measurements could yet be collected.
- `prepareTokenSliceClones` sorts and merges the `[]any`, `[]byte`, and `[]lexer.BinaryObject` backing regions by start address.
- `cloneTokenValueWithSeen` nevertheless linearly scanned each sorted region collection for every matching payload. With many disjoint payloads this lookup component can grow quadratically.

## Implementation
- Replace the three linear region searches with `sort.Search` for the greatest region start address not exceeding the payload pointer.
- Retain alignment, offset, capacity, and containment checks before returning a cloned view.
- Keep region ordering and clone population behavior unchanged.
- Extend `BenchmarkNewTokenSnapshot` with 512 disjoint byte-slice payloads to exercise the many-region case.

## Completion checklist
- [x] Confirmed region collections are sorted during preparation.
- [x] Changed lookup for `[]any` regions to logarithmic predecessor search.
- [x] Changed lookup for `[]byte` regions to logarithmic predecessor search.
- [x] Changed lookup for BinaryObject table regions to logarithmic predecessor search.
- [x] Preserved post-lookup bounds/capacity validation and clone semantics.
- [x] Added a many-disjoint-byte-slices benchmark to the existing Parser benchmark.
- [x] No new test file; changes remain in parser/parser.go and parser/parser_test.go.
- [ ] Run gofmt, go test ./parser, full tests, race, vet, and benchmark -benchmem when a runnable Go environment is available.
- [ ] Compare before/after benchmark measurements; no performance percentage is claimed until measured.
- [ ] Review CI independently; runner failures do not block subsequent work.

## Validation
GitHub repository operations do not execute Go code. The changes have not been formatted or compiled in a Go runtime in this session. Existing extensive aliasing/cycle tests are retained but have not been executed here.
