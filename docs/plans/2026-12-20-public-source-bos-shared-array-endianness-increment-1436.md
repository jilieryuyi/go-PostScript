# Increment 1436 — Public-source BOS shared-array byte-order matrix

Date: 2026-12-20
Branch: `main`

## Goal
Extend the public-source integration matrix to cover shared Type 9 array references across all four BOS token variants. Existing shared-array end-to-end coverage exercises type 128, while recent byte-order integration cases use a single acyclic reference or a cyclic graph. Verify sibling roots that point to the same object-table record are independently expanded with identical values for token types 128–131.

## Planned work
- [x] 1436.1 Verify CI #3621 passed gofmt, full tests, 100% Lexer/Parser statement coverage, Race, all Fuzz targets and Vet for Increment 1435.
- [x] 1436.2 Inspect existing shared-reference tests and confirm the public-source four-byte-order gap.
- [x] 1436.3 Archive this plan before implementation; add coverage to existing `parser/parser_test.go` only.
- [x] 1436.4 Added public-source cases for BOS token types 128–131 with two top-level Type 9 arrays referencing the same third record, surrounded by ASCII names.
- [x] 1436.5 Asserted both sibling arrays are materialized independently with distinct child storage and each contains integer 42.
- [x] 1436.6 Asserted top-level ASCII/BOS/ASCII ordering and two-child BOS wrapper structure.
- [x] CI #3623 passed gofmt, full tests, and retained 100% Lexer/Parser statement coverage.
- [x] CI #3623 passed Race, all three configured Fuzz targets, and Vet.
- [x] Updated syntax matrix and development plan/status/log with CI #3623 evidence; increment closed.

## Constraints
- Directly on `main`.
- Reuse `bosParserSource` and `bosParserObject`.
- No new test files; keep parser tests consolidated.
- No production changes unless a reproducible defect is exposed.
- Do not infer complete shared-reference graph conformance from this focused matrix.

## Acceptance
- All four BOS token variants preserve two sibling references to the same target record.
- Each sibling expands to its own AST array containing integer 42.
- ASCII prefix/suffix roots and BOS wrapper order remain correct.
- Full hosted CI passes for the source revision.


## Final validation
- CI #3623 (run `50614650673`, source SHA `431056590c24a5e8464b227757c84d47e8577133`) completed successfully.
- gofmt, `go test ./...`, Lexer/Parser 100.0% statement coverage and gate, Race, all three configured Fuzz targets, and Vet passed.
