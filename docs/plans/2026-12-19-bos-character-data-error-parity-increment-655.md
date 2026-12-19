# Increment 655 — BOS character-data error parity and recovery cursor

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: verify malformed non-empty name/string ranges produce stable diagnostics and preserve the lexer cursor identically for normal and extended BOS headers.
- Test placement: add one table-driven test to the existing `lexer/lexer_test.go` BOS group.
- Production changes: only if a concrete defect is exposed.
- Acceptance criteria:
  - [ ] Exercise BOS encodings 128–131.
  - [ ] Exercise normal and extended headers with identical malformed name and string ranges.
  - [ ] Assert stable error category/message and BOS-start error position.
  - [ ] Assert failure leaves the cursor at the corresponding header boundary and does not consume payload bytes.
  - [ ] Call `Next()` again and verify the next read begins at the preserved payload boundary.
  - [ ] Compare the diagnostics across normal/extended header variants.
  - [ ] Keep tests in `lexer/lexer_test.go`; no extra test files.
  - [ ] Run gofmt, focused Lexer tests, and full `go test ./...` where execution is available; record only actual outcomes.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- CI policy: CI failures do not block independent development increments.
