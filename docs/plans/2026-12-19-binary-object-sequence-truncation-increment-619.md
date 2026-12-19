# Increment 619 — Binary Object Sequence truncation and recovery

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: lexer
- Scope: specify BOS header/payload truncation positions, declared-size boundary errors, and incremental recovery.
- Test placement: extend lexer/lexer_test.go; no new test file.
- Production changes: only if observed behavior violates intended scanner guarantees.
- Acceptance criteria:
  - [ ] Cover incomplete normal and extended headers.
  - [ ] Cover sequence size smaller than header and payload length exceeding remaining input.
  - [ ] Verify error positions point to the BOS token start.
  - [ ] Verify subsequent Next begins at the first unconsumed byte and makes deterministic progress.
  - [ ] Cover big- and little-endian token variants.
  - [ ] Record local validation and CI status accurately.
