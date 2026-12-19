# Increment 615 — binary real IEEE-754 edge semantics

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: lexer
- Scope: extend binary object sequence real decoding tests beyond the existing ordinary 1.5 sample.
- Test placement: keep coverage in lexer/lexer_test.go; no new test file.
- Production changes: only if tests expose an implementation defect.
- Acceptance criteria:
  - [ ] Exercise positive and negative zero, positive and negative infinity, and NaN binary32 payloads.
  - [ ] Exercise all four binary object sequence byte-order variants (big, little, big-header/native-real, little-header/native-real).
  - [ ] Verify signed-zero sign and infinity sign; verify NaN classification without relying on NaN equality.
  - [ ] Keep the existing real-decoding tests grouped in lexer/lexer_test.go.
  - [ ] Record local test/gofmt and CI outcomes honestly; CI failure does not block development.
