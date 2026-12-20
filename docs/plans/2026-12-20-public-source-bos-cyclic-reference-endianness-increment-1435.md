# Increment 1435 — Public-source BOS cyclic-reference byte-order matrix

Date: 2026-12-20
Branch: `main`

## Goal
Extend the public-source BOS byte-order matrix from acyclic subsidiary arrays to recursive Type 9 array-reference graphs. Existing tests cover two-node cycles through the parser token API for type 128, while recent source-level tests cover all four byte orders for acyclic references. Verify cycle closure and depth boundaries for all four on-disk BOS variants through `ParseSourceWithMaxDepth`.

## Planned work
- [x] 1435.1 Verify CI #3619 passed gofmt, full tests, 100% Lexer/Parser statement coverage, Race, all Fuzz targets and Vet for Increment 1434.
- [x] 1435.2 Inspect `TestParseBOSArrayReferenceGraphsEndToEnd` and existing source integration tests; identify gap: two-node cycles are exercised through manually tokenized input only for BOS type 128, not the four public-source byte-order variants.
- [x] 1435.3 Archive this plan before implementation; extend existing `parser/parser_test.go` only.
- [ ] 1435.4 Build a public source case per BOS token type 128–131 with a two-node Type 9 reference cycle and ASCII names before/after.
- [ ] 1435.5 Assert maxDepth 3 rejects cycle closure and maxDepth 4 accepts it for all four variants.
- [ ] 1435.6 Assert finite AST cycle leaf, expected top-level order, and prefix/suffix preservation.
- [ ] 1435.7 Run gofmt, full tests, retain 100% Lexer/Parser statement coverage.
- [ ] 1435.8 Verify hosted CI including Race, all Fuzz targets and Vet; repair evidence-backed failures.
- [ ] 1435.9 Update syntax matrix and development records with exact evidence; close only after hosted CI succeeds.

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
