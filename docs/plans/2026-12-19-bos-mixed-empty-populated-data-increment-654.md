# Increment 654 — BOS mixed empty and populated character data

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: strengthen the BOS character-data matrix for multiple zero-length values mixed with valid name/string ranges.
- Test placement: add one table-driven test to the existing `lexer/lexer_test.go` BOS test group.
- Production changes: only if a concrete defect is exposed.
- Acceptance criteria:
  - [ ] Exercise BOS encodings 128–131.
  - [ ] Place multiple zero-length strings and an empty array before non-empty name/string records.
  - [ ] Give zero-length values extreme and otherwise misleading offsets; verify those offsets are ignored.
  - [ ] Use non-empty name and string ranges sharing one contiguous character-data area, with distinct slices.
  - [ ] Verify all decoded values, object count, top-level count, token byte span, and EOF offset.
  - [ ] Compare `All()` and repeated `Next()` token results for the valid fixture.
  - [ ] Keep all tests in `lexer/lexer_test.go`; no extra test files.
  - [ ] Run gofmt, focused Lexer tests, and full `go test ./...` where execution is available; record only actual outcomes.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- CI policy: CI failures do not block independent development increments.
