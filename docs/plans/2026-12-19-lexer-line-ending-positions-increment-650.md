# Increment 650 — Lexer physical line-ending and mixed-token position invariants

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; Go tests not executed
- Module: `lexer`
- Scope: verify CR, LF, CRLF, and form-feed handling across comments, literal strings, escaped line continuations, and opaque binary string payloads; confirm following-token source positions.
- Test placement: append focused table-driven tests to `lexer/lexer_test.go`; do not create another test file.
- Production changes: only if a test demonstrates a concrete mismatch in position accounting.
- Acceptance criteria:
  - [x] Cover CR, LF, and CRLF as standalone token separators.
  - [x] Cover comments terminated by CR, LF, CRLF, and form feed.
  - [x] Cover literal strings containing CR/LF/CRLF and escaped line endings.
  - [x] Cover binary string payloads containing line endings, including CRLF split at the payload boundary.
  - [x] Assert byte offsets and line/column positions for tokens after each construct.
  - [x] Keep all tests in `lexer/lexer_test.go`.
  - [ ] Run gofmt, focused Lexer tests, and full `go test ./...`; not executed through the GitHub connection, so no pass is claimed.
  - [x] Update the incremental plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- CI policy: CI failures do not block independent development increments.

- Implementation: `lexer/lexer_test.go`, `TestLexerLineEndingPositionInvariants`.
- Test commit: `61862829aec60c59ef26025c654b6a0c2ce603b5`.

- CI: Go CI run `50441702867` and Runner Diagnostic run `50441702934` both failed; their job records expose no steps/log URLs, so the root cause is unknown. CI failure does not block development.
