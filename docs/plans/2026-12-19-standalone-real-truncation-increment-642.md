# Increment 642 — standalone binary Real truncation and cursor boundaries

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: lock down truncated four-byte payload behavior for standalone binary Real token codes 138, 139, and 140.
- Test placement: extend `lexer/lexer_test.go`; no new test file.
- Production changes: only if tests expose a concrete defect.
- Acceptance criteria:
  - [ ] Cover payload lengths 0, 1, 2, and 3 for each token code.
  - [ ] Assert the exact truncation error and its source position.
  - [ ] Assert the lexer cursor remains immediately after the introducer; incomplete payload bytes are not partially consumed.
  - [ ] Assert complete four-byte payloads remain accepted and preserve the following token boundary (existing boundary matrix remains in place).
  - [ ] Run gofmt, focused Lexer tests, and full suite when a Go runner is available; report unexecuted checks honestly.
  - [ ] Archive completion in plan, development plan, status, and log.
