# Increment 1435 — Public-source BOS cyclic-reference byte-order matrix

Date: 2026-12-20
Branch: `main`

## Goal
Extend the public-source BOS byte-order matrix from acyclic subsidiary arrays to recursive Type 9 array-reference graphs. Existing tests cover two-node cycles through the parser token API for type 128, while recent source-level tests cover all four byte orders for acyclic references. Verify cycle closure and depth boundaries for all four on-disk BOS variants through `ParseSourceWithMaxDepth`.

## Planned work
- [x] 1435.1 Verify CI #3619 passed gofmt, full tests, 100% Lexer/Parser statement coverage, Race, all Fuzz targets and Vet for Increment 1434.
- [x] 1435.2 Inspect `TestParseBOSArrayReferenceGraphsEndToEnd` and existing source integration tests; identify gap: two-node cycles are exercised through manually tokenized input only for BOS type 128, not the four public-source byte-order variants.
- [x] 1435.3 Archive this plan before implementation; extend existing `parser/parser_test.go` only.
- [x] 1435.4 Added public-source cases for all four BOS token types (128–131), each with a two-node Type 9 cycle and ASCII prefix/suffix.
- [x] 1435.5 Asserted maxDepth 3 rejects cycle closure and maxDepth 4 accepts it for all four variants.
- [x] 1435.6 Asserted finite AST cycle leaf and reference metadata, top-level order, and prefix/suffix preservation.
- [x] CI #3621 passed gofmt, full tests, and retained 100% Lexer/Parser statement coverage.
- [x] CI #3621 passed Race, all three configured Fuzz targets, and Vet.
- [x] Updated syntax matrix and development plan/status/log with CI #3621 evidence; increment closed.

## Constraints
- Directly on `main`.
- Reuse `bosParserSource` and `bosParserObject`.
- No new test files; keep parser tests consolidated.
- No production changes unless a reproducible defect is exposed.
- Do not claim full recursive-reference conformance from this focused two-node cycle matrix.

## Acceptance
- All four BOS token variants reject cycle closure at maxDepth 3 and accept at maxDepth 4.
- The resulting AST represents the cycle as a finite leaf, with ASCII prefix/suffix roots intact.
- Full hosted CI passes for the source revision.


## CI correction record
- CI #3620 (run `50614120842`, source SHA `d373b0ef2668555027b196f2bae94e06f1a91e1e`) passed gofmt, coverage gates, all three Fuzz targets and Vet, but full tests and Race failed because the test expected the cycle-closing node to carry offset 0. The AST correctly retains the repeated record's own Type 9 reference (offset 1, length 1).
- Corrected the assertion to expect the original repeated record reference in commit `2a4470d3a1533499cee2bc168e5b4e9b9fdceaaf`. Final source CI run is pending discovery; do not close the increment before it passes.


## Final validation
- CI #3621 (run `50614314370`, source SHA `2a4470d3a1533499cee2bc168e5b4e9b9fdceaaf`) completed successfully.
- gofmt, `go test ./...`, Lexer/Parser 100.0% statement coverage and gate, Race, all three configured Fuzz targets, and Vet passed.
- CI #3620 test expectation mismatch was corrected; no production code changes were required.
