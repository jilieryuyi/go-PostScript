# Increment 657 — BOS valid character-data interval matrix

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: broaden valid BOS character-data interval coverage for data-area starts, final-byte ends, shared end positions, nested/contained ranges, and mixed empty references.
- Test placement: one table-driven test in the existing `lexer/lexer_test.go` BOS section.
- Production changes: only if a concrete decoding defect is demonstrated.
- Acceptance criteria:
  - [ ] Cover BOS encodings 128–131.
  - [ ] Cover a non-empty name/string beginning at the first character-data byte and a range ending at the final payload byte.
  - [ ] Cover distinct ranges sharing the same end position and one range fully contained in another.
  - [ ] Mix empty string/array references with valid non-empty name/string references and confirm empty offsets remain ignored.
  - [ ] Exercise normal and extended headers.
  - [ ] Compare complete token streams from `All()` and repeated `Next()`, including trailing PostScript input and EOF positions.
  - [ ] Keep all tests in `lexer/lexer_test.go`; do not create extra test files.
  - [ ] Run gofmt, focused Lexer tests, and full `go test ./...` where execution is available; record only actual outcomes.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- CI policy: CI failures do not block independent development increments.
