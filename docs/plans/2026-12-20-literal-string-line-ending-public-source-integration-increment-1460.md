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
- [x] Reviewed Lexer and Parser test inventory; existing Lexer tests cover all three line endings, while public ParseSource integration covered CRLF but not bare CR/LF.
- [x] Added table-driven public ParseSource coverage for bare CR, bare LF, and CRLF literal-string normalization inside an array.
- [x] Asserted decoded values, original raw spellings/source slices, exact byte/line/column spans, and following /after 9 name/integer positions.
- [x] Tests and two representative Fuzz seeds remain in parser/parser_test.go; no new test file.
- [x] gofmt and go test ./... pass.
- [x] Hosted CI #3669 (`50644413683`) passed Lexer/Parser 100.0% statement coverage gates, Race, all three configured Fuzz targets, Vet, diagnostics upload, and job completion.
- [x] No CI failures remained; all required gates succeeded.
- [x] Updated root plan, status, and development log; Increment 1460 closed after CI success.

## Test organization
Use parser/parser_test.go and existing Lexer tests in lexer/lexer_test.go. No additional test files.

## Risks / constraints
- CRLF is one logical line ending but two source bytes; byte offsets and columns must follow the Lexer contract.
- Bare CR and LF each normalize to a single newline in the decoded string.
- Do not infer full PLRM conformance from this focused integration increment.


## Implementation update
- Extended Parser public-source integration with table-driven CR, LF, and CRLF cases. All three decode to the same newline-normalized string while retaining their distinct source byte lengths and correct following operand positions.
- Added bare CR and bare LF inputs to the existing `FuzzParserNeverPanics` seed corpus; retained the existing CRLF coverage.
- Source commits: `1e91e1f3767d3c67cfdced0aee36599baab86e18`, `9a386b5cd2c3cd762947396b3849577b1ed17752` (formatting correction). No production changes or new test files.
- Hosted CI validation pending for final source SHA `9a386b5cd2c3cd762947396b3849577b1ed17752`.


## Validation closure
- Final tested source SHA: `9a386b5cd2c3cd762947396b3849577b1ed17752`.
- CI #3669 (`50644413683`) completed with conclusion `success`; every step passed, including formatting, full tests, 100.0% Lexer/Parser coverage, Race, all Fuzz targets, Vet, diagnostics upload, and cleanup.
- Increment 1460 is COMPLETE.
