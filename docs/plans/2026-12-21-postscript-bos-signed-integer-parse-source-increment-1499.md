# Increment 1499 — BOS signed-integer ParseSource composite-context matrix

## Goal
Close the public ParseSource integration gap for Binary Object Sequence Type 1 signed 32-bit integer records. Verify signed boundary decoding and AST semantics in both byte orders and all existing composite contexts.

## Audit
- Existing Lexer coverage exercises binary integer boundaries and BOS record decoding.
- Existing Parser coverage has a Type 1 record used for tag metadata, but that test does not assert the materialized integer atom.
- Recent ParseSource integration increments cover Boolean/Null/Mark, radix integers, and IEEE-754 reals; no focused Type 1 signed-integer context matrix was found.
- Reuse `bosParserSource` and `bosParserObject`; keep the test in `parser/parser_test.go`.

## Planned work
- [x] Archive this plan before implementation.
- [x] Build a Type 1 fixture for int32 minimum, -1, 0, and int32 maximum.
- [x] Exercise top-level BOS, nested ASCII array, procedure, and dictionary value contexts.
- [x] Cover big-endian and little-endian BOS headers/payloads.
- [x] Assert Integer atom kind, int64 sign extension/value, literal execution attribute, BOS child order, and exact source byte spans.
- [x] Keep all tests grouped in `parser/parser_test.go`; do not add a test file.
- [x] Run hosted CI on the final source SHA; require gofmt, all tests, both 100% statement-coverage gates, Race, all three Fuzz targets, and Vet.

## Acceptance criteria
All four signed int32 boundary values round-trip through public ParseSource with identical AST semantics in both byte orders and all selected contexts. CI passes every required step.

## Constraints
- Branch: `main` only.
- No production changes unless a reproducible defect is found.
- No new test files.
- Preserve exact byte offsets; do not assume binary payload bytes leave line coordinates unchanged.

## Dependency / baseline
- Increment 1498 source SHA `ba171a74e0c97f24f3e2edd02143d87f3ac9d766` passed CI #3759 (run `50666470327`), including all 20 job steps.


## Completion
- Final source SHA: `94dc97a6d923baaba8c42874d8e44ffe63f3cb49`.
- CI #3761 (run `50666861311`) concluded `success`; all workflow steps passed: gofmt, `go test ./...`, Lexer/Parser 100% statement-coverage gates, coverage artifact upload, Race, all three Fuzz targets, `go vet ./...`, diagnostics upload, and cleanup.
- Increment 1499 is complete. Tests remain consolidated in `parser/parser_test.go`; no production changes and no new test files.
