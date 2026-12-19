# Increment 622 — BOS shared array-reference boundaries

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: lexer
- Scope: verify multiple array records can reference the same final object-record range without misalignment or overrun.
- Test placement: extend lexer/lexer_test.go; no new test file.
- Production changes: only if tests expose a defect.
- Acceptance criteria:
  - [ ] Two top-level array references share the same subsidiary range.
  - [ ] The shared range ends exactly at the object-record boundary.
  - [ ] Cover all four BOS encodings.
  - [ ] Verify offsets, lengths, subsidiary values, and following token alignment.
  - [ ] Record CI and local validation honestly.
