# Increment 656 — BOS partial record boundary and All/Next parity

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; Go tests not executed
- Module: `lexer`
- Scope: exercise overlapping name/string character-data references whose earliest start falls inside an 8-byte object record, and verify both public lexer APIs report the same failure without consuming the BOS payload.
- Test placement: add one table-driven test to the existing `lexer/lexer_test.go` BOS test group.
- Production changes: only if a concrete defect is exposed.
- Acceptance criteria:
  - [x] Exercise BOS encodings 128–131.
  - [x] Combine overlapping non-empty string and name ranges with earliest offset at a non-record-aligned byte.
  - [x] Exercise normal and extended headers.
  - [x] Compare `Next()` and `All()` error type, message, and source position.
  - [x] Verify both APIs leave the cursor at the end of the header, before payload bytes.
  - [x] Keep tests in `lexer/lexer_test.go`; no extra test files.
  - [ ] Local gofmt, focused Lexer tests, and full `go test ./...` were not executed through the GitHub connection; no pass is claimed.
  - [x] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- CI policy: CI failures do not block independent development increments.

- Implementation: lexer/lexer_test.go, TestLexBOSPartialRecordBoundaryAllNextParity.
- Test commit: 724134acfd7efeef9d0ad506f372709eb97b6301.
- CI lookup for the test commit returned no workflow runs; no CI pass is claimed.
