# Increment 643 — binary integer and fixed-point truncation matrix

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: validate truncation diagnostics and cursor boundaries for binary Integer token codes 132–136 and fixed-point token code 137.
- Test placement: extend `lexer/lexer_test.go`; no new test file.
- Production changes: only if a concrete decoder defect is exposed.
- Acceptance criteria:
  - [ ] Cover all incomplete payload lengths for signed 32-bit, signed 16-bit, and signed 8-bit Integer encodings.
  - [ ] Cover missing fixed-point representation header and all incomplete payload lengths for big/little-endian 16-/32-bit representations.
  - [ ] Assert diagnostic token code/required payload length, source position, and cursor offset after the last fully consumed field.
  - [ ] Cover invalid fixed-point representation byte and its cursor boundary.
  - [ ] Run gofmt, focused Lexer tests, and full suite when a Go runner is available; report unexecuted checks honestly.
  - [ ] Archive completion in plan, development plan, status, and log.
