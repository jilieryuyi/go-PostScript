# Increment 648 — Lexer arbitrary-byte robustness fuzz target

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: establish a deterministic Go fuzz target for arbitrary PostScript byte input, covering both bulk tokenization and incremental `Next` traversal.
- Test placement: extend the existing `lexer/lexer_test.go`; do not add a separate test file.
- Production changes: only if fuzzing or seed execution demonstrates a concrete defect.
- Acceptance criteria:
  - [ ] Add representative seeds for empty input, ordinary syntax, malformed delimiters/strings, high bytes, and BOS token prefixes.
  - [ ] Exercise both `All` and repeated `Next` on independent Lexer instances.
  - [ ] Bound per-input work so fuzz cases cannot cause unbounded token-looping in the test harness.
  - [ ] Keep the test colocated in `lexer/lexer_test.go`.
  - [ ] Run gofmt, focused Lexer tests, and the full Go test suite when an execution environment is available; do not claim unrun tests passed.
  - [ ] Archive implementation and CI outcome in the development plan, status, and log.
- CI policy: failures or unavailable workflow diagnostics do not block independent increments.
