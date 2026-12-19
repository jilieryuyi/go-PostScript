# Increment 651 — Binary token truncation and stream-continuity invariants

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: systematically exercise every supported binary token encoding at all truncation boundaries and verify that complete binary tokens compose correctly with following ordinary PostScript tokens.
- Test placement: extend `lexer/lexer_test.go`; retain the existing binary test grouping and do not create another test file.
- Production changes: only when a new test demonstrates a concrete defect.
- Acceptance criteria:
  - [ ] Add representative complete byte fixtures for supported token types 128–146 and 149, including native-real and both byte orders where applicable.
  - [ ] For each fixture, truncate at every non-empty prefix and assert a lexical error with a stable origin position.
  - [ ] Compare first errors from `All()` and `Next()` for every truncation.
  - [ ] Append an ordinary integer token to each complete fixture and assert exact token order, values, and source offsets.
  - [ ] Cover unsupported types 147/148 and unassigned types 150–159 with explicit error expectations.
  - [ ] Keep tests in `lexer/lexer_test.go`; do not add production changes unless justified by a failing case.
  - [ ] Run gofmt, focused Lexer tests, and full `go test ./...` where execution is available; record only actual outcomes.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- CI policy: CI failures do not block independent development increments.
