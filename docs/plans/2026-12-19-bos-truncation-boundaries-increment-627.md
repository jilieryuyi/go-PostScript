# Increment 627 — BOS truncated header and payload boundaries

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: exercise every truncation boundary in normal and extended BOS headers and payloads.
- Test placement: extend `lexer/lexer_test.go`; do not add another test file.
- Production changes: only when a reproducible panic, incorrect error position, or bounds defect is found.
- Acceptance criteria:
  - [ ] Cover truncation at each normal-header byte boundary.
  - [ ] Cover truncation at each extended-header byte boundary.
  - [ ] Cover truncated object-record payloads and truncated character-data ranges.
  - [ ] Assert errors are returned as `*LexError` at the BOS token start, with BOS context.
  - [ ] Run or query tests/CI where possible and accurately record unavailable execution.
