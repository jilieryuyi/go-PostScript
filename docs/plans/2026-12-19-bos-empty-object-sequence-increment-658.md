# Increment 658 — BOS empty object-sequence boundaries

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; Go tests not executed
- Module: `lexer`
- Scope: define the empty Binary Object Sequence boundary for all four BOS encodings, including normal and extended headers.
- Test placement: add one focused test to the existing `lexer/lexer_test.go` BOS section; do not add a new test file.
- Production changes: only if the boundary test demonstrates a concrete decoder defect.
- Acceptance criteria:
  - [x] Cover BOS token types 128–131.
  - [x] Cover empty object payloads with top-level count zero under normal and extended headers.
  - [x] Verify the BOS token contains an empty object slice and preserves its declared header metadata.
  - [x] Append an ordinary PostScript integer and verify exact token order, offsets, and EOF.
  - [x] Compare `All()` with repeated `Next()` for the complete stream.
  - [x] Keep tests grouped in `lexer/lexer_test.go`; do not create additional test files.
  - [x] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [x] Record actual test/format/coverage execution status; do not claim unrun checks passed.
- CI policy: runner/CI failures do not block independent development increments.

- Implementation: `lexer/lexer_test.go`, `TestLexBOSEmptyObjectSequenceHeaderBoundaries`.
- Test commit: `5ce0c155189439fc18cdd967ed78521578f6e3be`.
- CI lookup for the test commit returned no push workflow runs and no status checks; no CI pass is claimed.
- Local gofmt, focused Lexer tests, full `go test ./...`, and coverage were not executed through the GitHub connection; no test pass or coverage result is claimed.
