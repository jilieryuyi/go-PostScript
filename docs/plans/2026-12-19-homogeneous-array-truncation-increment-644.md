# Increment 644 — homogeneous number-array truncation boundaries

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: test binary homogeneous-number-array token 149 header truncation, representation validation, count decoding, and payload truncation cursor boundaries.
- Test placement: extend `lexer/lexer_test.go`; no new test file.
- Production changes: only if tests expose a concrete defect.
- Acceptance criteria:
  - [ ] Cover each incomplete length of the three-byte array header.
  - [ ] Cover incomplete element payloads for 16-/32-bit integer/fixed-point and float32 representations, including both byte orders.
  - [ ] Assert error positions and cursor offsets after complete header consumption.
  - [ ] Cover invalid representation headers and zero-element arrays.
  - [ ] Run gofmt, focused Lexer tests, and full suite when a Go runner is available; report unexecuted checks honestly.
  - [ ] Archive completion in plan, development plan, status, and log.
