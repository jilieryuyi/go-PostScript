# Increment 641 — independent binary Real float32 boundaries

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: exercise standalone binary Real token codes 138 (big-endian), 139 (little-endian), and 140 (native-endian) across IEEE-754 special and finite boundaries.
- Test placement: extend existing `lexer/lexer_test.go`; no new test file.
- Production changes: only if a concrete decoder defect is found.
- Acceptance criteria:
  - [ ] Cover positive/negative zero, positive/negative infinity, quiet NaN, positive/negative minimum subnormal, maximum subnormal, minimum normal, next-after-one, and positive/negative maximum finite.
  - [ ] Exercise token codes 138, 139, and 140; native payload bytes must use `binary.NativeEndian`.
  - [ ] Assert Real token kind, float64 type, exact float32-to-float64 conversion for finite values, sign of zero/infinity, and NaN semantics.
  - [ ] Verify the following textual token starts at the exact byte offset after the 4-byte payload.
  - [ ] Run gofmt, focused Lexer tests, and full suite when a Go runner is available; report unexecuted checks honestly.
  - [ ] Archive completion in plan, development plan, status, and log.
