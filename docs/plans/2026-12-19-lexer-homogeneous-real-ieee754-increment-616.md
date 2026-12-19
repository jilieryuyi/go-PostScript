# Increment 616 — homogeneous-array IEEE-754 edge semantics

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: lexer
- Scope: cover IEEE-754 special binary32 values in homogeneous number arrays.
- Test placement: extend lexer/lexer_test.go; no new test file.
- Production changes: only if a focused test exposes a decoding defect.
- Acceptance criteria:
  - [ ] Cover positive/negative zero, positive/negative infinity, and quiet NaN.
  - [ ] Exercise representations 48, 176, 49, and 177 (big/little endian and native-real forms).
  - [ ] Verify signed-zero/infinity signs and NaN classification.
  - [ ] Verify exact payload consumption by successfully lexing a following ASCII token.
  - [ ] Record formatting, test, and CI status accurately; CI failure does not block progress.
