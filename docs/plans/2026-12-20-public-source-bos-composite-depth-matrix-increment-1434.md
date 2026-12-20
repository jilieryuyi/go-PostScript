# Increment 1434 — Public-source BOS byte-order and composite-depth matrix

Date: 2026-12-20
Branch: `main`

## Goal
Bridge the remaining integration gap between the four on-disk BOS byte-order variants and the parser's shared composite-depth budget. Existing tests cover all four BOS variants at top level, and separately cover BOS depth accounting using manually constructed tokens. Exercise the cross-product through the public source-byte APIs.

## Planned work
- [x] 1434.1 Verify CI #3616 passed gofmt, full tests, 100% Lexer/Parser statement coverage, Race, all Fuzz targets and Vet for Increment 1433.
- [x] 1434.2 Inspect existing depth-boundary tests and end-to-end source fixtures; confirm coverage gap is specifically the four byte-order variants nested in ASCII arrays, procedures and dictionaries via `ParseSourceWithMaxDepth`.
- [x] 1434.3 Add one focused test to existing `parser/parser_test.go`; no new test files or production changes planned.
- [x] 1434.4 Built twelve source cases (four BOS token variants × three ASCII composite kinds) with a referenced subsidiary array.
- [x] 1434.5 Asserted maxDepth 2 rejects the combined nesting and maxDepth 3 accepts the exact boundary for every case.
- [x] 1434.6 Accepted cases assert enclosing composite kind and nested integer 73; rejected cases assert nil program and the expected depth SyntaxError.
- [ ] 1434.7 Run gofmt, full tests, retain 100% Lexer/Parser statement coverage.
- [ ] 1434.8 Verify hosted CI including Race, all Fuzz targets and Vet; repair evidence-backed failures.
- [ ] 1434.9 Update syntax matrix and development records with exact evidence; close only after hosted CI succeeds.

## Constraints
- Directly on `main`.
- Reuse existing `bosParserSource` and `bosParserObject` helpers.
- Keep tests consolidated in `parser/parser_test.go`.
- No production changes unless tests expose a reproducible implementation defect.
- Describe the result as a focused integration matrix, not complete BOS conformance.

## Acceptance
- All 12 byte-order/composite combinations reject at depth 2 and accept at depth 3.
- Accepted ASTs preserve wrapper/composite structure and decode integer 73.
- Full hosted CI passes for the source revision.
