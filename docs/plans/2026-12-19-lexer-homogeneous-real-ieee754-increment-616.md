# Increment 616 — homogeneous-array IEEE-754 edge semantics

- Date: 2026-12-19
- Branch: main
- Status: Implemented; validation pending
- Module: lexer
- Scope: cover IEEE-754 special binary32 values in homogeneous number arrays.
- Test placement: extend lexer/lexer_test.go; no new test file.
- Production changes: only if a focused test exposes a decoding defect.
- Acceptance criteria:
  - [x] Cover positive/negative zero, positive/negative infinity, and quiet NaN.
  - [x] Exercise representations 48, 176, 49, and 177 (big/little endian and native-real forms).
  - [x] Verify signed-zero/infinity signs and NaN classification.
  - [x] Verify exact payload consumption by successfully lexing a following ASCII integer token.
  - [x] Test added to existing lexer/lexer_test.go; no new file or production changes. Formatting/tests and CI outcome are recorded below after checking available validation.
