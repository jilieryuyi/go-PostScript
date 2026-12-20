# Increment 1460 — Literal-string line-ending normalization through public ParseSource

Date: 2026-12-20
Branch: main
Status: PLANNED

## Goal
Close the public API integration gap for PostScript literal-string line-ending normalization. Exercise bare CR, bare LF, and CRLF inside nested literal strings through ParseSource, and prove source spans and subsequent operands remain byte-accurate.

## Evidence and rationale
- Lexer-level normalization has dedicated coverage in lexer/lexer_test.go.
- Existing Parser integration verifies raw CRLF normalization, octal escapes, and escaped CRLF continuation.
- The consolidated public-source coverage does not yet exercise bare CR and bare LF normalization inside nested composites.
- This is a focused integration-test increment. Do not change production code unless a reproducible discrepancy is demonstrated.

## Scope
- Inspect existing Lexer line-ending tests and Parser source integration tests before editing.
- Extend the existing literal-string integration test or add one adjacent table-driven test in parser/parser_test.go; do not create another test file.
- Cover bare CR, bare LF, and CRLF normalization in literal string payloads inside an array or procedure.
- Assert decoded value, original token spelling, exact source byte slice, start/end byte offsets and line/column positions, plus the following operand's value and position.
- Add representative seeds to the existing FuzzParserNeverPanics corpus only where they add meaningful variation.
- Preserve existing 100.0% Lexer and Parser statement coverage gates.
- No production changes without failing evidence.

## Acceptance
- [ ] Existing Lexer and Parser test inventory reviewed; no duplicate equivalent public integration test.
- [ ] Public ParseSource tests cover CR, LF, and CRLF literal-string normalization.
- [ ] Exact raw spelling, decoded value, source slices, byte offsets, line/column positions, and following operand validated.
- [ ] Tests remain grouped in parser/parser_test.go; no new test file.
- [ ] gofmt and go test ./... pass.
- [ ] Hosted CI passes Lexer/Parser 100.0% statement coverage gates, Race, all configured Fuzz targets, Vet, diagnostics upload, and job completion.
- [ ] Diagnose and fix every CI failure before marking COMPLETE.
- [ ] Update root plan, status, and development log incrementally; close only after all CI gates pass.

## Test organization
Use parser/parser_test.go and existing Lexer tests in lexer/lexer_test.go. No additional test files.

## Risks / constraints
- CRLF is one logical line ending but two source bytes; byte offsets and columns must follow the Lexer contract.
- Bare CR and LF each normalize to a single newline in the decoded string.
- Do not infer full PLRM conformance from this focused integration increment.
