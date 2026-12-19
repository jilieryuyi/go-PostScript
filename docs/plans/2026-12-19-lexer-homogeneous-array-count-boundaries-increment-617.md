# Increment 617 — homogeneous-array count and integer boundaries

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: lexer
- Scope: exercise empty and maximum uint16 homogeneous-array counts, plus signed integer boundaries across assigned 16/32-bit fixed-point representations.
- Test placement: extend lexer/lexer_test.go; do not create another test file.
- Production changes: only if tests expose a real defect.
- Acceptance criteria:
  - [ ] Empty arrays decode to a non-nil empty value and leave the next token aligned.
  - [ ] Count 65535 is decoded without truncation or panic; verify first/last values and following token.
  - [ ] Signed min/max values are preserved for all eight integer representation selectors (0, 31, 32, 47, 128, 159, 160, 175).
  - [ ] Record local validation and CI outcomes without claiming unavailable test execution.
