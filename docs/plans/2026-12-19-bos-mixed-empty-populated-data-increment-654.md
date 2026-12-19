# Increment 654 — BOS mixed empty and populated character data

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; Go tests not executed
- Module: `lexer`
- Scope: strengthen the BOS character-data matrix for multiple zero-length values mixed with valid name/string ranges.
- Test placement: add one table-driven test to the existing `lexer/lexer_test.go` BOS test group.
- Production changes: only if a concrete defect is exposed.
- Acceptance criteria:
  - [x] Exercise BOS encodings 128–131.
  - [x] Place multiple zero-length strings and an empty array before non-empty name/string records.
  - [x] Give zero-length values extreme and otherwise misleading offsets; verify those offsets are ignored.
  - [x] Use non-empty name and string ranges sharing one contiguous character-data area, with distinct slices.
  - [x] Verify all decoded values, object count, top-level count, token byte span, and EOF offset.
  - [x] Compare `All()` and repeated `Next()` token results for the valid fixture.
  - [x] Keep all tests in `lexer/lexer_test.go`; no extra test files.
  - [ ] Local gofmt, focused Lexer tests, and full `go test ./...` were not executed through the GitHub connection; no pass is claimed.
  - [x] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- CI policy: CI failures do not block independent development increments.

- Implementation: lexer/lexer_test.go, TestLexBOSMultipleEmptyValuesWithPopulatedCharacterData.
- Test commit: c1580f4982e7ecaff3651193275eabd0ab889cf3.
- CI lookup for the test commit returned no workflow runs; no CI pass is claimed.
