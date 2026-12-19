# Increment 640 — float32 finite and subnormal boundary matrix

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: extend the existing BOS real and homogeneous-number-array IEEE-754 tests with finite-range and subnormal boundary bit patterns.
- Test placement: add cases to the two existing IEEE-754 test matrices in `lexer/lexer_test.go`; no new test file.
- Production changes: only if a concrete decoder defect is demonstrated.
- Acceptance criteria:
  - [ ] Cover positive and negative minimum subnormal, maximum subnormal, minimum normal, next representable value above 1.0, and maximum finite float32.
  - [ ] Run each case through all four BOS byte-order/native-real variants and all four homogeneous real representations.
  - [ ] Compare decoded float64 values exactly to the float32-to-float64 conversion, preserving negative sign where applicable.
  - [ ] Keep existing zero, infinity, and NaN coverage intact.
  - [ ] Run gofmt, focused Lexer tests, and full Go suite when a Go runner is available; report unexecuted checks honestly.
  - [ ] Archive completion in plan, development plan, status, and log.
