# Increment 618 — homogeneous-array truncation diagnostics and recovery

- Date: 2026-12-19
- Branch: main
- Status: Implemented; CI queued, local validation unavailable
- Module: lexer
- Scope: pin down error position and deterministic incremental Next behavior after truncated homogeneous-array headers/payloads.
- Test placement: extend lexer/lexer_test.go; no new test file.
- Production changes: only if observed behavior violates the documented scanner contract or prevents deterministic recovery.
- Acceptance criteria:
  - [x] Assert malformed homogeneous array errors are LexError at the token start.
  - [x] Cover truncated representation/count header, zero payload, partial four-byte payload, and partial two-byte-element payload.
  - [x] Verify a subsequent Next call returns the remaining ASCII integer 42 at the expected byte offset.
  - [x] Verify repeated Next calls reach stable EOF without panic or looping.
  - [x] Added tests to existing lexer/lexer_test.go; no production changes or extra test files. Validation status recorded below.
