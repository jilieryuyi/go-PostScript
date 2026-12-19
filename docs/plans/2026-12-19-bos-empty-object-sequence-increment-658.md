# Increment 658 — BOS empty object-sequence boundaries

- Date: 2026-12-19
- Branch: `main`
- Status: Planned; implementation pending
- Module: `lexer`
- Scope: define the empty Binary Object Sequence boundary for all four BOS encodings, including normal and extended headers.
- Test placement: add one focused test to the existing `lexer/lexer_test.go` BOS section; do not add a new test file.
- Production changes: only if the boundary test demonstrates a concrete decoder defect.
- Acceptance criteria:
  - [ ] Cover BOS token types 128–131.
  - [ ] Cover empty object payloads with top-level count zero under normal and extended headers.
  - [ ] Verify the BOS token contains an empty object slice and preserves its declared header metadata.
  - [ ] Append an ordinary PostScript integer and verify exact token order, offsets, and EOF.
  - [ ] Compare `All()` with repeated `Next()` for the complete stream.
  - [ ] Keep tests grouped in `lexer/lexer_test.go`; do not create additional test files.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record actual test/format/coverage execution status; do not claim unrun checks passed.
- CI policy: runner/CI failures do not block independent development increments.
