# Increment 813 — fixed-point numeric end-to-end parser matrix

- Date: 2026-12-19
- Branch: main
- Status: Implemented; runtime validation pending
- Module: parser
- Prior coverage: Lexer tests already exercise signed fixed-point mantissa boundaries and every legal scale for BOS objects and homogeneous arrays. Parser tests currently include representative fixed-point cases, but do not assert the full source-to-AST conversion matrix.
- Scope: add end-to-end parser integration coverage for BOS type-2 fixed-point real objects and homogeneous fixed-point number arrays.
- Test placement: extend existing `parser/parser_test.go`; no new test file.
- Acceptance criteria:
  - [x] Exercise all legal scales (1–31 for 32-bit BOS records; 1–31 for 32-bit and 1–15 for 16-bit homogeneous arrays) and signed mantissa boundaries.
  - [x] Cover big-endian and little-endian source representations.
  - [x] Confirm scale-zero values remain Integer atoms and nonzero scales become Real atoms.
  - [x] Confirm homogeneous array children preserve the same numeric kinds and exact scaled values.
  - [x] Updated development plan/status and parser coverage records.
  - [ ] gofmt, focused parser tests, full tests, race, vet, and coverage not executed in this GitHub-only session; no pass claimed.
  - [ ] CI check pending; CI failures do not block development.

- CI: Go CI #2656 and Runner Diagnostic #2270 failed. Both jobs returned empty step lists; log downloads returned `BlobNotFound`, so the root cause is unavailable. CI failure does not block development.
