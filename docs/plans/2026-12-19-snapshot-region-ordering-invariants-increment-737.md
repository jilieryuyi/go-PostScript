# Increment 737 — snapshot region ordering invariants

**Date:** 2026-12-19  
**Branch:** main  
**Status:** Test coverage committed; runtime validation pending.

## Audit findings
- Increment 736 introduced binary-search predecessor lookups over the prepared region arrays.
- Correctness depends on each region array being strictly ordered by start address and having no overlapping intervals after merge.
- Discovery deduplicates exact pointer/capacity pairs, sorts the views, merges overlaps, and retains adjacent ranges as separate regions.
- Zero-length views with nonzero capacity still represent backing storage and must participate in the interval model; nil and zero-capacity views are intentionally skipped.

## Scope
Add one focused invariant test in `parser/parser_test.go`:
- Build overlapping, disjoint, and zero-length/nonzero-capacity views for `[]any`, `[]byte`, and `[]lexer.BinaryObject`.
- Discover the snapshot regions.
- Assert each resulting region list has positive capacities, strictly increasing start addresses, and non-overlapping intervals.

No production change and no new test file.

## Completion checklist
- [x] Audited preparation, sorting, merging, and binary-search preconditions.
- [x] Added a single grouped Parser test covering all three mutable region types.
- [x] Included overlapping views, disjoint views, and zero-length views with spare capacity.
- [x] Kept all Parser tests in parser/parser_test.go.
- [x] No production code changes.
- [ ] Run gofmt, focused test, go test ./parser, full tests, race, vet, and benchmarks when a runnable Go environment is available.
- [ ] Review CI independently; runner failures do not block subsequent work.

## Validation
The GitHub repository API does not execute Go code. Formatting, compilation, and test execution have not been performed in this session; no pass is claimed.
