# Increment 656 — BOS partial record boundary and All/Next parity

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: exercise overlapping name/string character-data references whose earliest start falls inside an 8-byte object record, and verify both public lexer APIs report the same failure without consuming the BOS payload.
- Test placement: add one table-driven test to the existing `lexer/lexer_test.go` BOS test group.
- Production changes: only if a concrete defect is exposed.
- Acceptance criteria:
  - [ ] Exercise BOS encodings 128–131.
  - [ ] Combine overlapping non-empty string and name ranges with earliest offset at a non-record-aligned byte.
  - [ ] Exercise normal and extended headers.
  - [ ] Compare `Next()` and `All()` error type, message, and source position.
  - [ ] Verify both APIs leave the cursor at the end of the header, before payload bytes.
  - [ ] Keep tests in `lexer/lexer_test.go`; no extra test files.
  - [ ] Run gofmt, focused Lexer tests, and full `go test ./...` where execution is available; record only actual outcomes.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- CI policy: CI failures do not block independent development increments.
