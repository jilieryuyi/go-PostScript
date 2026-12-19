# Increment 653 — BOS non-monotonic character-data offsets

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; Go tests not executed
- Module: `lexer`
- Scope: verify BOS string/name data references when record order differs from ascending character-data offset order, and verify exact data-region endpoint handling.
- Test placement: extend the existing BOS character-data tests in `lexer/lexer_test.go`; no new test file.
- Production changes: only if a concrete defect is exposed.
- Acceptance criteria:
  - [x] Exercise all four BOS encodings (128–131).
  - [x] Include a string record whose data offset is later than a subsequent name record's offset.
  - [x] Include an ordinary record after the data-bearing records to ensure record-region discovery scans all records.
  - [x] Verify decoded name/string bytes, exact record count, top-level count, and BOS token byte span.
  - [x] Verify the character data interval ending exactly at payload end is accepted.
  - [x] Verify an ordinary PostScript token after the BOS token is still parsed with exact byte offsets.
  - [x] Keep the test in `lexer/lexer_test.go`; no extra test files.
  - [ ] Local gofmt, focused Lexer tests, and full `go test ./...` were not executed through the GitHub connection; no pass is claimed.
  - [x] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- CI policy: CI failures do not block independent development increments.

- Implementation: lexer/lexer_test.go, TestLexBOSNonMonotonicCharacterDataOffsets.
- Test commit: 5a7b7b9615cbb1c7a82b2d49741c4c3ca6780d1b.
- CI lookup for the test commit returned no workflow runs; no CI pass is claimed.
