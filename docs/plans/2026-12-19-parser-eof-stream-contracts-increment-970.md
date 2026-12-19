# Parser EOF stream contracts — Increment 970

## Context
Increment 969 began Parser coverage closure. The existing Parser tests remain grouped in `parser/parser_test.go`. The current implementation has explicit top-level branches for missing EOF, non-zero-width EOF, malformed EOF payload, and trailing tokens, but these contracts need focused regression assertions.

## Scope
- Continue directly on `main`.
- Add table-driven tests to the existing `parser/parser_test.go`; do not create another Parser test file.
- Assert exact error messages, positions, and parser cursor/depth rollback or caching behavior where applicable.
- Do not change parser behavior merely to increase coverage.
- CI failures or unavailable logs are recorded as evidence and do not block the next implementation increment.

## Checklist
- [x] Missing EOF is rejected at the last token's end position.
- [x] Non-zero-width EOF is rejected at its start position.
- [x] Structural EOF payload violations are rejected.
- [x] Any token after EOF is rejected at the EOF position.
- [x] Repeated Parse calls preserve the cached result/error and parser state.
- [x] Update the incremental plan, status, and development log after implementation.
- [ ] Inspect fresh CI/coverage evidence; do not claim local test execution when unavailable.

## Acceptance
All new cases stay in `parser/parser_test.go`, validate existing public/internal contracts without weakening checks, and are committed on `main`. Full-suite and coverage status remain explicitly reported.
