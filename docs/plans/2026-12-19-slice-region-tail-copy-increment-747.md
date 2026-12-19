# Increment 747 — copy only uncovered tails when merging clone regions

**Date:** 2026-12-19  
**Branch:** main  
**Status:** Production optimization and documentation committed; runtime validation pending.

## Audit finding
The sorted interval-union passes for `[]any`, `[]byte`, and `[]lexer.BinaryObject` copied every incoming view into the accumulated source region, including views fully contained by the current union. A family of overlapping suffix views therefore repeatedly copied data already represented in the merged region.

## Implementation
Updated all three region-merging passes in parser/parser.go:
- Fully covered views no longer trigger a copy.
- When a view extends the union, allocate the expanded region, copy the prior merged prefix once, then copy only the newly uncovered tail from the extending view.
- Keep region sorting, overlap boundaries, and final clone allocation behavior unchanged.

The optimization relies on the interval overlap denoting shared backing storage; the existing prefix already contains the values in the overlap, so copying the same overlap again is redundant.

No new test file was added. Existing parser tests exercise overlapping and transitive overlapping views, adjacent independent regions, cycles, and cross-token identity.

## Completion checklist
- [x] Inspect []any region merge.
- [x] Inspect []byte region merge.
- [x] Inspect BinaryObject region merge.
- [x] Avoid copying fully covered views.
- [x] Copy only newly uncovered tails for extending views.
- [x] Update DEVELOPMENT_PLAN.md and DEVELOPMENT_STATUS.md.
- [ ] Run gofmt and focused overlap regression tests.
- [ ] Run go test ./parser and go test ./....
- [ ] Run race, vet, and BenchmarkNewTokenSnapshot suffix-view cases.

## Validation
GitHub file operations do not execute Go commands. Formatting, compilation, tests, race, vet, and benchmark measurements have not been run in this session. No speedup or passing test result is claimed.

## CI follow-up
- Go CI #2569 and Runner Diagnostic #2183 failed on production commit 56d25dd.
- Both jobs returned null step lists and null log URLs; log downloads returned BlobNotFound (404).
- Root cause is unavailable. Local formatting, compilation, tests, and benchmarks remain unexecuted.
