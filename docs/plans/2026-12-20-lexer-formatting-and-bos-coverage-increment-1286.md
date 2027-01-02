# Increment 1286 — repair Lexer formatting and uncovered BOS branches

Date: 2026-12-20
Branch: `main`

## CI evidence
- Go CI #3430 (run `50572763541`) started on source `c417ec5b5dcaefce40e0463e02b2f4a0c7a3f50c`, then was cancelled by the subsequent Increment 1285 test push. Its available logs nevertheless completed the format, package test/coverage, Race, Fuzz, and Vet steps.
- Formatting failed only for `lexer/lexer_test.go`: one extra blank line before `TestLexBOSHeaderCRLFAcrossStagedReads`.
- Lexer coverage was 99.7% (752/754 statements). The two uncovered branches are `lexer/binary.go:387-390` (CRLF split at a staged read boundary) and `lexer/binary.go:562-564` (unaligned name offset whose range extends past the payload end).
- Parser coverage was 100.0% (699/699).
- Parser and VM package tests reported multiple failures; detailed failures are recorded for separate follow-up triage. Race also failed because the test suite failed; no `WARNING: DATA RACE` was found in the captured log.
- Lexer tests failed in several BOS boundary expectation groups. These are independent of the two missing coverage branches and must be reconciled against current implementation/spec before changing assertions.
- Fuzz targets and `go vet` completed successfully in the available log.
- CI #3431 (run `50573383158`) was queued for Increment 1285 source and is superseded by this source/test increment.

## Tasks
- [x] Archive this plan before edits.
- [x] Removed the extra blank line in existing `lexer/lexer_test.go` (`ea8b5ba`).
- [x] Added a staged-read CRLF regression with the normal header's final CR pairing with the first payload LF; verifies the BOS end position.
- [x] Added a BOS name-range regression for an unaligned in-payload offset whose declared range crosses the payload end; asserts the boundary diagnostic.
- [ ] Keep all new tests in `lexer/lexer_test.go`; no new test file.
- [ ] Run CI and confirm Lexer reaches 100.0% while all tests remain green.
- [ ] Separately triage Parser/VM/BOS failures from CI #3430; do not bulk-change expectations without PLRM/API evidence.

## Validation
- Coverage profile artifact from CI #3430: Lexer 99.7%, Parser 100.0%.
- Go tests on CI #3430: Lexer, Parser, VM failed; see job logs.
- Race: failed with test failures; no data-race warning observed.
- Fuzz lexer, parser source, arbitrary parser token streams: passed.
- go vet: passed.
- No local Go test execution claimed.

## Acceptance
- gofmt check passes.
- Lexer coverage is exactly 100.0%.
- All regressions stay in the existing Lexer test file.
- CI status is reported accurately; no test pass is claimed until observed.
