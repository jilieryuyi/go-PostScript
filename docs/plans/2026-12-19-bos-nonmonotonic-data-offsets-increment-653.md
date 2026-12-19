# Increment 653 — BOS non-monotonic character-data offsets

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: verify BOS string/name data references when record order differs from ascending character-data offset order, and verify exact data-region endpoint handling.
- Test placement: extend the existing BOS character-data tests in `lexer/lexer_test.go`; no new test file.
- Production changes: only if a concrete defect is exposed.
- Acceptance criteria:
  - [ ] Exercise all four BOS encodings (128–131).
  - [ ] Include a string record whose data offset is later than a subsequent name record's offset.
  - [ ] Include an ordinary record after the data-bearing records to ensure record-region discovery scans all records.
  - [ ] Verify decoded name/string bytes, exact record count, top-level count, and BOS token byte span.
  - [ ] Verify the character data interval ending exactly at payload end is accepted.
  - [ ] Verify an ordinary PostScript token after the BOS token is still parsed with exact byte offsets.
  - [ ] Keep the test in `lexer/lexer_test.go`; no extra test files.
  - [ ] Run gofmt, focused Lexer tests, and full `go test ./...` where execution is available; record only actual outcomes.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- CI policy: CI failures do not block independent development increments.
