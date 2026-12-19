# Increment 635 — BOS header length and scanner-boundary invariants

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: exercise normal and extended BOS header size boundaries, declared payload length, trailing input preservation, and scanner cursor behavior on truncated input.
- Test placement: append to `lexer/lexer_test.go`; no new test files.
- Production changes: only if the tests demonstrate a concrete decoder defect.
- Acceptance criteria:
  - [ ] Cover normal and extended headers for all four BOS encodings.
  - [ ] Cover declared total size equal to header size, smaller than header, and larger than available input.
  - [ ] Verify bytes following a valid BOS sequence remain available to the next token scan.
  - [ ] Verify truncated header/payload errors report stable start positions and leave a documented cursor position.
  - [ ] Verify declared BOS length consumes exactly its own payload, not trailing tokens.
  - [ ] Record CI and local test status accurately; CI failure or absence does not block progress.
