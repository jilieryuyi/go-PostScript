# Increment 648 — Lexer arbitrary-byte robustness fuzz target

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; local Go tests not executed
- Module: `lexer`
- Scope: establish a deterministic Go fuzz target for arbitrary PostScript byte input, covering both bulk tokenization and incremental `Next` traversal.
- Test placement: extend the existing `lexer/lexer_test.go`; do not add a separate test file.
- Production changes: only if fuzzing or seed execution demonstrates a concrete defect.
- Acceptance criteria:
  - [x] Add representative seeds for empty input, ordinary syntax, malformed delimiters/strings, high bytes, and BOS token prefixes.
  - [x] Exercise both `All` and repeated `Next` on independent Lexer instances.
  - [x] Bound per-input work so fuzz cases cannot cause unbounded token-looping in the test harness.
  - [x] Keep the test colocated in `lexer/lexer_test.go`.
  - [ ] Run gofmt, focused Lexer tests, and the full Go test suite; not executed through the GitHub connection, so no test pass is claimed.
  - [x] Archive implementation in the plan, development plan, status, and log.
- CI policy: failures or unavailable workflow diagnostics do not block independent increments.

- Implementation: `lexer/lexer_test.go`, `FuzzLexerArbitraryByteInputDoesNotPanic`.
- Test commit: pending documentation and CI follow-up.
