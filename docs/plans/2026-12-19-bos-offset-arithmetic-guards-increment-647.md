# Increment 647 — BOS offset arithmetic and integer-boundary validation

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: verify 32-bit on-disk offsets and 16-bit lengths at their extreme values without arithmetic wraparound or invalid slicing.
- Test placement: extend `lexer/lexer_test.go`; no new test file.
- Production changes: only if a regression or missing guard is demonstrated.
- Acceptance criteria:
  - [ ] Exercise maximum unsigned 32-bit string/name offsets with non-empty lengths.
  - [ ] Exercise maximum positive signed 16-bit name length and maximum unsigned 16-bit string length.
  - [ ] Exercise maximum aligned array offset and maximum array length.
  - [ ] Cover all four BOS encodings and normal/extended headers through the lexer entry point.
  - [ ] Assert deterministic LexError position and cursor boundary; ensure no panic or wrapped acceptance.
  - [ ] Preserve valid end-exclusive character-data boundary behavior.
  - [ ] Run gofmt, focused Lexer tests, and full suite if available; otherwise state unexecuted checks.
  - [ ] Archive completion in plan, development plan, status, and log.
