# Increment 1429 — Seed public ParseSource parity fuzzing with representative PS/EPS programs

Date: 2026-12-20
Branch: `main`

## Goal
Promote the authored Level 1/2/3 and EPS representative source fragments into the existing `FuzzParseSourcePublicAPIParity` seed corpus. This makes the public API parity and AST-invariant fuzz target continuously exercise realistic document/program structures in addition to synthetic and malformed byte streams.

## Planned work
- [x] 1429.1 Inspect the existing parser fuzz inventory and confirm `FuzzParseSourcePublicAPIParity` already compares `ParseSource` with the explicit Lexer → Parser pipeline and validates recursive AST invariants.
- [x] 1429.2 Confirm all fuzz targets and parser tests are consolidated in the existing `parser/parser_test.go`; no new test file is needed.
- [x] 1429.3 Added four representative valid source seeds (Level 1 page output, Level 2 page-device dictionary, Level 3 DeviceN and EPS vector page) to `FuzzParseSourcePublicAPIParity` in the existing `parser/parser_test.go`.
- [x] 1429.4 Added malformed near-neighbor seeds for an unterminated EPS procedure and mismatched dictionary/array closer; the parity harness checks equivalent errors and absence of partial ASTs.
- [ ] 1429.5 Run gofmt and full tests; preserve 100% Lexer/Parser statement coverage.
- [ ] 1429.6 Verify hosted CI including Race, all configured Fuzz targets and Vet; repair concrete failures.
- [ ] 1429.7 Update development plan/status/log and syntax matrix with exact evidence; close Increment 1427/1428 only when their latest source CI is green.

## Constraints
- Directly on `main`.
- Keep tests and fuzz seeds in `parser/parser_test.go`.
- Use authored compact PostScript examples; do not label them certified conformance corpus.
- Fuzz harness remains bounded to 512 input bytes.
- Do not add production changes or claim semantic operator/graphics conformance.

## Acceptance
- Six source seeds (four valid representative programs and two malformed near-neighbor variants) are included in the existing public API parity fuzz corpus.
- Ordinary test execution exercises the seeds; hosted Fuzz jobs exercise mutation around them.
- Full validation evidence is recorded before marking complete.
