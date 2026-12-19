# Increment 819 — decimal exponent malformed-name and overflow diagnostics

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: Parser public source API and lexical error propagation
- Motivation: Increment 818 proves valid exponent reals survive ParseSource. The same public entry point must preserve PostScript name classification for malformed numeric-like spellings and propagate genuine numeric overflow as the original Lexer error.
- Scope:
  - Extend the existing `parser/parser_test.go`; do not create another test file.
  - Exercise malformed exponent-like names (`1e`, `1e+`, `1e-`, `1E++2`, `1e2x`) through `ParseSource`.
  - Verify each remains an executable Name atom with original spelling/value.
  - Exercise decimal exponent overflow through `ParseSource`; verify the original `*lexer.LexError`, message, and token-start position are preserved.
- Acceptance criteria:
  - [ ] Add grouped Parser API regression coverage in existing `parser/parser_test.go`.
  - [ ] Verify malformed numeric-like spellings remain Name tokens rather than Parser syntax errors.
  - [ ] Verify overflow returns the original lexical error classification and source position.
  - [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a runnable checkout/runner is available; do not claim unexecuted checks.
  - [ ] Inspect CI evidence; missing workflow runs/logs are infrastructure-unknown and do not block the next increment.
  - [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/PARSER_COVERAGE.md`.
- Test organization: keep Parser tests in `parser/parser_test.go`.
