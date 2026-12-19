# Increment 614 — parser non-positive depth fallback contract

- Date: 2026-12-19
- Branch: main
- Status: Implemented; validation pending
- Module: parser
- Scope: lock down NewWithMaxDepth behavior for zero and negative limits, including the documented safe default and ordinary nested parsing.
- Test placement: extend parser/parser_test.go; do not add a test file.
- Production changes: only if the focused contract test exposes a mismatch.
- Acceptance criteria:
  - [x] Verify zero, -1, and -256 all use the documented default depth.
  - [x] Verify 256 nested arrays parse with each non-positive limit.
  - [x] Verify 257 nested arrays are rejected with the default-depth SyntaxError.
  - [x] Kept the test in existing parser/parser_test.go; no new test file.
  - [ ] Record formatting, tests, and CI results honestly; CI failure does not block the next increment.
