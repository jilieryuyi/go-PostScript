# Increment 652 — BOS object attribute-bit matrix

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: validate the BOS object-record executable attribute bit independently from the seven-bit object type code across all supported object types and all four BOS encodings.
- Test placement: extend the existing BOS section in `lexer/lexer_test.go`; no new test file.
- Production changes: only if a concrete mismatch is exposed by the new matrix.
- Acceptance criteria:
  - [ ] Cover supported object codes 0, 1, 2, 3, 4, 5, 6, 9, and 10 with both executable-bit states.
  - [ ] Run the matrix for BOS encodings 128, 129, 130, and 131.
  - [ ] Assert type extraction, executable attribute preservation, and decoded values.
  - [ ] Assert the distinct encoded system-name literal semantics for object types 3 and 6.
  - [ ] Confirm all generated records remain valid and the top-level object count matches the matrix.
  - [ ] Keep tests grouped in `lexer/lexer_test.go`; no additional test files.
  - [ ] Run gofmt, focused Lexer tests, and full `go test ./...` where execution is available; record only actual outcomes.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- CI policy: CI failures do not block independent development increments.
