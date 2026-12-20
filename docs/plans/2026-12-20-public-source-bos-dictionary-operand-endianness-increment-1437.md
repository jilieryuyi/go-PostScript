# Increment 1437 — Public-source BOS dictionary operand byte-order matrix

Date: 2026-12-20
Branch: `main`

## Goal
Close the public-source integration gap for Binary Object Sequences used as both dictionary keys and values. The existing end-to-end fixture covers the two operand positions only with token type 128. Exercise both positions across all four BOS header/record byte-order variants (128–131), while preserving dictionary order and the following ASCII token.

## Planned work
- [x] 1437.1 Verify Increment 1436 CI #3623 passed formatting, full tests, Lexer/Parser 100% statement coverage and gate, Race, all configured Fuzz targets, and Vet.
- [x] 1437.2 Inspect the existing `TestParseSourceBOSInDictionaryKeyAndValuePositions` fixture and confirm its single-token-type coverage gap.
- [x] 1437.3 Archive this incremental plan before changing source.
- [ ] 1437.4 Extend the existing grouped parser test in `parser/parser_test.go` to token types 128, 129, 130 and 131; use the integer record byte order associated with each token variant.
- [ ] 1437.5 Assert both dictionary operands decode to their respective integer values, retain source offsets, and remain in key/value order.
- [ ] 1437.6 Assert the trailing `/after` ASCII name and its source span remain correct for every variant.
- [ ] 1437.7 Validate gofmt, `go test ./...`, Lexer/Parser 100% statement coverage, Race, all configured Fuzz targets, and Vet in hosted CI.
- [ ] 1437.8 Record CI evidence and close this increment in the plan, status, and development log.

## Constraints
- Work directly on `main`; do not create a branch.
- Keep tests for the parser module in the existing `parser/parser_test.go`; do not add a test file.
- Reuse `bosParserSource` and `bosParserObject` where practical.
- Keep the change test-focused unless it exposes a reproducible production defect.
- A failed CI run must be diagnosed and corrected before marking the increment complete.

## Acceptance
- All four BOS token variants parse as a dictionary key and value through public `ParseSource`.
- The dictionary contains exactly the expected ordered operands (17, 29).
- The following `/after` token retains its expected value and byte span.
- Hosted CI passes all required validation steps for the final source revision.

- Replacement CI #3625 (run `50615300972`) caught a stale `native: true` struct-literal field left after removing the native flag. The parser package consequently failed to compile; this was a test-fixture compile error, not a production defect.
- Removed the stale field in commit `0244a6e3402d90ac6d6238353be799eb4ec87624`; next CI run is the validation gate.


## Final validation
- Final source commit: `0244a6e3402d90ac6d6238353be799eb4ec87624`.
- CI #3626 (run `50615411595`) completed successfully: gofmt, `go test ./...`, Lexer and Parser 100.0% statement coverage with coverage gate, Race, all three configured Fuzz targets, and Vet.
- All four BOS variants passed the dictionary key/value public-source integration test; integer record byte order, AST operand order, source offsets, and trailing ASCII name assertions passed.
- Increment 1437 is complete.
