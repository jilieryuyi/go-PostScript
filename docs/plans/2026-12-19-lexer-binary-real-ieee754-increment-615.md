# Increment 615 — binary real IEEE-754 edge semantics

- Date: 2026-12-19
- Branch: main
- Status: Implemented; validation pending
- Module: lexer
- Scope: extend binary object sequence real decoding tests beyond the existing ordinary 1.5 sample.
- Test placement: keep coverage in lexer/lexer_test.go; no new test file.
- Production changes: only if tests expose an implementation defect.
- Acceptance criteria:
  - [x] Exercise positive and negative zero, positive and negative infinity, and a quiet-NaN binary32 payload.
  - [x] Exercise all four binary object sequence byte-order variants (big, little, big-header/native-real, little-header/native-real).
  - [x] Verify signed-zero sign and infinity sign; verify NaN classification without relying on NaN equality.
  - [x] Added the focused test to existing lexer/lexer_test.go; no new test file or production changes.
  - [ ] Record local test/gofmt and CI outcomes honestly; CI failure does not block development.
