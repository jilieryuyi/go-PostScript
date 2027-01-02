# Increment 649 — Lexer error recovery and EOF state invariants

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; Go tests not executed
- Module: `lexer`
- Scope: verify deterministic behavior after lexical errors, stable repeated EOF results, and consistent error reporting between `All` and incremental `Next`.
- Test placement: extend `lexer/lexer_test.go`; do not create another test file.
- Production changes: only when a concrete behavioral defect is demonstrated.
- Acceptance criteria:
  - [x] Add table-driven malformed inputs that cover immediate delimiter errors and malformed names/strings.
  - [x] For recoverable errors, verify subsequent tokens never move source offsets backwards.
  - [x] For terminal unterminated constructs, verify EOF is stable across repeated calls.
  - [ ] Compare first-error position/message from `All` and `Next`.
  - [x] Keep all cases in `lexer/lexer_test.go`.
  - [ ] Run gofmt, focused Lexer tests, and full `go test ./...`; not executed through the GitHub connection, so no pass is claimed.
  - [x] Update development plan, status, and log with implementation and CI results.
- CI policy: CI failures do not block independent development increments.

- Implementation: `lexer/lexer_test.go`, `TestLexerErrorRecoveryAndEOFState`.
- Test commit: `cc99ac713023c626fd78aa78ed08109530575406`.
- CI: Go CI run `50441533534` and Runner Diagnostic run `50441533570` both failed. Their job records expose no steps or log URLs, so the root cause is unconfirmed; no test pass is claimed and this does not block further work.
