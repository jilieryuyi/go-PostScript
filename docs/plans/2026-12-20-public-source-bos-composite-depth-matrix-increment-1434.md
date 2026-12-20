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
- [x] CI #3619 passed gofmt, full tests, and retained 100% Lexer/Parser statement coverage.
- [x] CI #3619 passed Race, all three configured Fuzz targets, and Vet.
- [x] Updated syntax matrix and development plan/status/log with CI #3619 evidence; increment closed.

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


## CI correction record
- CI #3617 (run `50613409386`, source SHA `35773cafefbacaaaab7f10de71f2ea8ba615343e`) failed: the new struct field spacing needed gofmt, and the dictionary case incorrectly expected one AST child instead of its key/value pair. The implementation itself was not implicated.
- Corrected gofmt alignment in commit `e4674b36e1eb4d25fbaf31ad2ea8eab27642c392`, then corrected dictionary operand indexing/count in commit `de01aa700014a7873123c7b357c416fee475f850`.
- CI #3619 (run `50613646814`, final source SHA `de01aa700014a7873123c7b357c416fee475f850`) is pending. Do not close this increment until that run passes all required checks.


## Final validation
- CI #3619 (run `50613646814`, source SHA `de01aa700014a7873123c7b357c416fee475f850`) completed successfully.
- gofmt, `go test ./...`, Lexer/Parser 100.0% statement coverage and gate, Race, all three configured Fuzz targets, and Vet passed.
- CI #3617 failure was corrected as documented above; no production changes were required.
