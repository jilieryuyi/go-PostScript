# Increment 813 — fixed-point numeric end-to-end parser matrix

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: parser
- Prior coverage: Lexer tests already exercise signed fixed-point mantissa boundaries and every legal scale for BOS objects and homogeneous arrays. Parser tests currently include representative fixed-point cases, but do not assert the full source-to-AST conversion matrix.
- Scope: add end-to-end parser integration coverage for BOS type-2 fixed-point real objects and homogeneous fixed-point number arrays.
- Test placement: extend existing `parser/parser_test.go`; no new test file.
- Acceptance criteria:
  - [ ] Exercise all legal scales (1–31 for 32-bit, 1–15 for 16-bit) and signed mantissa boundaries.
  - [ ] Cover big-endian and little-endian source representations.
  - [ ] Confirm scale-zero values remain Integer atoms and nonzero scales become Real atoms.
  - [ ] Confirm homogeneous array children preserve the same numeric kinds and exact scaled values.
  - [ ] Update development plan/status and parser coverage records.
  - [ ] Runtime validation is reported honestly; do not claim tests passed unless executed.
  - [ ] Check CI; CI failures do not block development.
