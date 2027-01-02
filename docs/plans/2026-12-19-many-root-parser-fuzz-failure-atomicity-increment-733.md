# Increment 733 — many-root Parser fuzz failure atomicity

**Date:** 2026-12-19  
**Branch:** main  
**Status:** Fuzz target implementation committed; runtime fuzzing pending.

## Audit findings
- Parser already contains extensive fuzz coverage for arbitrary token streams, EOF layouts, mixed nesting, sequential composite failures, and nested rollback.
- Lexer already contains fuzz targets for forward progress, lossless spans, BOS public API consistency, and malformed binary payloads.
- A remaining useful dimension is a variable-length prefix of several completed top-level composite roots followed by a malformed composite root. This checks rollback boundaries independently of how many prior roots have succeeded.

## Scope
- Generate one to six valid top-level composite roots with varying Array, Procedure, and Dictionary kinds.
- Append a malformed composite root and vary its failure among Illegal token, mismatched closer, explicit EOF, and missing EOF.
- Assert the whole Parse operation returns no partial Program, reports the expected diagnostic position, rolls back only to the failing root opener, restores depth, and caches the failure.
- Keep the target in parser/parser_test.go; no new test file and no production changes.

## Completion checklist
- [x] Fuzz inventory completed for Parser and Lexer.
- [x] Gap documented and bounded to multi-root failure atomicity.
- [x] New fuzz target and deterministic seeds added to existing Parser test file.
- [ ] gofmt and focused seed execution performed.
- [ ] Run focused fuzzing and go test ./parser / go test ./....
- [ ] Run race, vet, and coverage when runtime is available.
- [ ] Review CI independently; infrastructure failures do not block subsequent work.

## Validation
GitHub repository operations do not execute Go code. Fuzz seeds are checked into the test corpus, but they have not been executed in this environment; no test or fuzz pass is claimed.
