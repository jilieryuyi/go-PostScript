# Increment 1469 — Nested IEEE-754 values through public ParseSource

Date: 2026-12-20
Branch: main
Status: COMPLETE

## Goal
Extend the bit-exact IEEE-754 public ParseSource checks from top-level atoms into all three composite forms supported by the parser: arrays, procedures, and dictionaries.

## Audit
- Increment 1468 validates nine IEEE-754 boundary spellings as top-level Real atoms.
- TestParseNestedNumericFormsPreserveValuesAndSourcePositions validates ordinary numeric forms in arrays, procedures, and dictionary values, but not extreme binary64 values.
- A narrow nested integration test closes this boundary without duplicating the full numeric conversion matrix.

## Scope
- Add one table-driven test to parser/parser_test.go alongside the existing numeric ParseSource tests.
- Exercise representative boundary values in an array, procedure, and dictionary value: largest finite, smallest positive subnormal, and negative underflow-to-zero.
- Assert the composite node kind and child structure, exact float64 bits, Real token type, original spelling, non-executable flag, and source byte/line/column span.
- Keep tests in the existing parser test file; no production changes unless a reproducible defect appears.

## Acceptance
- [x] Add nested boundary-value cases for ArrayNode, ProcedureNode, and DictionaryNode.
- [x] Assert exact float64 bit patterns including signed negative zero.
- [x] Assert token metadata and source spans.
- [x] Keep tests consolidated in parser/parser_test.go.
- [x] gofmt and go test ./... pass.
- [x] Hosted CI passes formatting, full tests, Lexer/Parser 100.0% coverage gates, Race, all Fuzz targets, Vet, diagnostics upload, and cleanup.
- [x] Fix any CI failure before marking COMPLETE.
- [x] Update detailed plan, DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md, and DEVELOPMENT_LOG.md incrementally.

## Risks / constraints
- Dictionary children are represented as alternating key/value nodes; assert the numeric value at the correct child index.
- Compare math.Float64bits so negative zero is not lost.
- Avoid claiming comprehensive numeric conformance from a representative nested integration test.


## Implementation update
- [x] Added TestParseSourceNestedDecimalRealIEEE754Boundaries in parser/parser_test.go.
- [x] Covered largest finite in an array, smallest positive subnormal in a procedure, and negative underflow-to-zero in a dictionary value.
- [x] Asserted composite node kinds, exact float64 bits, Real atom metadata, source spelling, and CRLF-aware byte/line/column spans.
- [x] No new test files or production changes.
- Source commit: `e96139340ffc91e26a5c659fc63337acfaad3608`.
- [x] Hosted CI validation pending.


## Final validation — COMPLETE
- [x] Tested source commit: `e96139340ffc91e26a5c659fc63337acfaad3608`.
- [x] GitHub Actions CI #3694 (`50649438589`) concluded `success`.
- [x] All steps passed: gofmt, `go test ./...`, Lexer/Parser 100.0% statement coverage gates, Race Detector, all three Fuzz targets, `go vet ./...`, diagnostics upload, runner cleanup, and job completion.
- [x] Test-only change in parser/parser_test.go; no new test files or production changes.
