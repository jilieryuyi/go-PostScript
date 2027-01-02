# Parser BOS envelope boundary matrix — Increment 971

## Context
Increment 970 added malformed EOF stream regressions. Continue Parser coverage work with a narrowly scoped boundary matrix for the BOS envelope validator. The existing Parser tests are intentionally consolidated in `parser/parser_test.go`.

## Scope
- Work directly on `main`.
- Exercise the 4-byte versus 8-byte BOS header threshold at top-level counts 255 and 256.
- Verify the minimum total-size boundary and exact object-record capacity on both sides of that threshold.
- Verify metadata validation is skipped only for the documented all-zero source-position case, while positioned spans must match the declared total size.
- Add tests to the existing `parser/parser_test.go`; no new Parser test file.
- Do not modify production behavior unless a test exposes a real contract defect.
- Record CI status separately; CI failure does not block further work.

## Checklist
- [x] Test normal header threshold at count 255.
- [x] Test extended header threshold at count 256.
- [x] Test total-size below header and exact header-only boundaries.
- [x] Test exact maximum record count and one-record overflow.
- [x] Existing source-span matching/mismatch cases were reviewed; no duplicate regression added.
- [x] Update development plan, status, and log.
- [x] Inspect CI evidence; format check failure on #2948 skipped normal tests; corrected field alignment in follow-up commit #058f268; new CI run pending.

## Acceptance
All matrix cases are grouped in `parser/parser_test.go`, diagnostics match current validator contracts, and changes are committed to `main`. Test execution and coverage remain unverified until supported by actual runner output.


## Implementation record

Added `TestValidateBinarySequenceMetadataHeaderAndRecordBoundaries` to the existing `parser/parser_test.go`. It covers the 255/256 top-level count header transition, too-small header sizes, exact header-only boundaries, and exact/overflow record capacity for both header formats. No production code changes and no additional Parser test file.

## Verification boundary

- [ ] Go test execution and coverage profile pending; no local Go command output is available.
- CI for the test commit is queued/pending (Go CI #2948, Runner Diagnostic #2562). No test-pass claim.


## CI follow-up

Go CI #2948 reported a gofmt check failure before the normal test step, so the test step was skipped. The 100% Lexer/Parser coverage gate passed on the coverage-only run, but that is not a test pass. The field alignment was corrected in commit `058f2687d33d27fb682ea64ad03abaa927b41f56`; fresh CI is pending.
