# Increment 652 — BOS object attribute-bit matrix

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; Go tests not executed
- Module: `lexer`
- Scope: validate the BOS object-record executable attribute bit independently from the seven-bit object type code across all supported object types and all four BOS encodings.
- Test placement: extend the existing BOS section in `lexer/lexer_test.go`; no new test file.
- Production changes: only if a concrete mismatch is exposed by the new matrix.
- Acceptance criteria:
  - [x] Cover supported object codes 0, 1, 2, 3, 4, 5, 6, 9, and 10 with both executable-bit states.
  - [x] Run the matrix for BOS encodings 128, 129, 130, and 131.
  - [x] Assert type extraction, executable attribute preservation, and decoded values.
  - [x] Assert the distinct encoded system-name literal semantics for object types 3 and 6.
  - [x] Confirm all generated records remain valid and the top-level object count matches the matrix.
  - [x] Keep tests grouped in `lexer/lexer_test.go`; no additional test files.
  - [ ] Local gofmt, focused Lexer tests, and full `go test ./...` were not executed through the GitHub connection; no pass is claimed.
  - [x] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- CI policy: CI failures do not block independent development increments.

- Implementation: lexer/lexer_test.go, TestLexBOSObjectExecutableAttributeMatrix.
- Test commit: a8ed8a5f640065ce7af6d6b71e946ee2f7868f5c.
- CI lookup for the test commit returned no workflow runs; no CI pass is claimed.
