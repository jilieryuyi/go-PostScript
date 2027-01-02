# Increment 657 — BOS valid character-data interval matrix

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; Go tests not executed
- Module: `lexer`
- Scope: broaden valid BOS character-data interval coverage for data-area starts, final-byte ends, shared end positions, nested/contained ranges, and mixed empty references.
- Test placement: one table-driven test in the existing `lexer/lexer_test.go` BOS section.
- Production changes: only if a concrete decoding defect is demonstrated.
- Acceptance criteria:
  - [x] Cover BOS encodings 128–131.
  - [x] Cover a non-empty name/string beginning at the first character-data byte and a range ending at the final payload byte.
  - [x] Cover distinct ranges sharing the same end position and one range fully contained in another.
  - [x] Mix empty string/array references with valid non-empty name/string references and confirm empty offsets remain ignored.
  - [x] Exercise normal and extended headers.
  - [x] Compare complete token streams from `All()` and repeated `Next()`, including trailing PostScript input and EOF positions.
  - [x] Keep all tests in `lexer/lexer_test.go`; do not create extra test files.
  - [ ] Local gofmt, focused Lexer tests, and full `go test ./...` were not executed through the GitHub connection; no pass is claimed.
  - [x] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- CI policy: CI failures do not block independent development increments.

- Implementation: lexer/lexer_test.go, TestLexBOSValidCharacterDataIntervalMatrix.
- Test commit: eb3f687fac34e1889f67106d229b71ee633306f7.
- CI lookup for the test commit returned no workflow runs; no CI pass is claimed.
