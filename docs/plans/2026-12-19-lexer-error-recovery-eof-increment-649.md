# Increment 649 — Lexer error recovery and EOF state invariants

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: verify deterministic behavior after lexical errors, stable repeated EOF results, and consistent error reporting between `All` and incremental `Next`.
- Test placement: extend `lexer/lexer_test.go`; do not create another test file.
- Production changes: only when a concrete behavioral defect is demonstrated.
- Acceptance criteria:
  - [ ] Add table-driven malformed inputs that cover immediate delimiter errors and malformed names/strings.
  - [ ] For recoverable errors, verify subsequent tokens never move source offsets backwards.
  - [ ] For terminal unterminated constructs, verify EOF is stable across repeated calls.
  - [ ] Compare first-error position/message from `All` and `Next`.
  - [ ] Keep all cases in `lexer/lexer_test.go`.
  - [ ] Run gofmt, focused Lexer tests, full `go test ./...`, and record actual outcomes; do not claim unrun tests passed.
  - [ ] Update development plan, status, and log with implementation and CI results.
- CI policy: CI failures do not block independent development increments.
