# Increment 618 — homogeneous-array truncation diagnostics and recovery

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: lexer
- Scope: pin down error position and deterministic incremental Next behavior after truncated homogeneous-array headers/payloads.
- Test placement: extend lexer/lexer_test.go; no new test file.
- Production changes: only if observed behavior violates the documented scanner contract or prevents deterministic recovery.
- Acceptance criteria:
  - [ ] Assert malformed homogeneous array errors are LexError at the token start.
  - [ ] Cover truncation after complete header with zero and partial payload bytes.
  - [ ] Verify a subsequent Next call makes progress and returns the remaining valid ASCII token when the malformed payload was not consumed.
  - [ ] Verify truncated header errors and repeated Next calls do not panic or loop.
  - [ ] Record local validation and CI status accurately.
