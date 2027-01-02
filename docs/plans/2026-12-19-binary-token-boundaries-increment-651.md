# Increment 651 — Binary token truncation and stream-continuity invariants

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; local Go tests not executed
- Module: `lexer`
- Scope: systematically exercise every supported binary token encoding at all truncation boundaries and verify that complete binary tokens compose correctly with following ordinary PostScript tokens.
- Test placement: extend `lexer/lexer_test.go`; retain the existing binary test grouping and do not create another test file.
- Production changes: only when a new test demonstrates a concrete defect.
- Acceptance criteria:
  - [x] Add representative complete byte fixtures for supported token types 128–146 and 149, including native-real and both byte orders where applicable.
  - [x] For each fixture, truncate at every non-empty prefix and assert a lexical error with a stable origin position.
  - [x] Compare first errors from `All()` and `Next()` for every truncation.
  - [x] Append an ordinary integer token to each complete fixture and assert exact token order, values, and source offsets.
  - [x] Cover unsupported types 147/148 and unassigned types 150–159 with explicit error expectations.
  - [x] Keep tests in `lexer/lexer_test.go`; no production changes or additional test files were needed.
  - [ ] Run gofmt, focused Lexer tests, and full `go test ./...`; not executed through the GitHub connection, so no pass is claimed.
  - [x] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- CI policy: CI failures do not block independent development increments.

- Implementation: `lexer/lexer_test.go`, `TestLexBinaryTokenTruncationAndStreamContinuity` and `nativeFloat32Bytes`.
- Test commit: `0bab5f448ab31b814937aa8f8fbcc23a38a4bebc`.
- CI: Go CI run `50441857136` and Runner Diagnostic run `50441857183` failed. Job-step API returned empty step lists and job-log download returned BlobNotFound; the root cause is unavailable. CI failure does not block development.
