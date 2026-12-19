# Increment 619 — Binary Object Sequence truncation and recovery

- Date: 2026-12-19
- Branch: main
- Status: Implemented; CI queued, local validation unavailable
- Module: lexer
- Scope: specify BOS header/payload truncation positions, declared-size boundary errors, and incremental recovery.
- Test placement: extend lexer/lexer_test.go; no new test file.
- Production changes: only if observed behavior violates intended scanner guarantees.
- Acceptance criteria:
  - [x] Cover incomplete normal and extended headers in both byte orders.
  - [x] Cover sequence size smaller than header and declared payload exceeding remaining input in both byte orders.
  - [x] Verify errors are *LexError values positioned at the BOS token start.
  - [x] Verify subsequent Next returns integer 42 from the first unconsumed byte, followed by EOF.
  - [x] Cover big- and little-endian normal and extended sequence encodings.
  - [x] Tests added to existing lexer/lexer_test.go; no production changes or extra test files.
