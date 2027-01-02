# Increment 1433 — Sequential mixed BOS stream state isolation

Date: 2026-12-20
Branch: `main`

## Goal
Extend the mixed-source public API integration matrix from one BOS token per source to multiple consecutive BOS tokens with different byte orders in a single source stream. Verify each BOS sequence is consumed independently, each decoded root remains associated with its own payload, and ASCII suffix parsing resumes after the final sequence.

## Planned work
- [x] 1433.1 Verify CI #3615 passed gofmt, full tests, 100% Lexer/Parser statement coverage, Race, all Fuzz targets and Vet for Increment 1432.
- [x] 1433.2 Inspect existing BOS fixture helpers and parser tests for interleaved/multiple BOS token coverage; identify the integration gap: no compact end-to-end fixture places all four BOS header variants consecutively in one public ParseSource input.
- [x] 1433.3 Keep the new subtest inside existing `TestParseSourceMixedASCIIAndBinaryPrograms` in `parser/parser_test.go`.
- [x] 1433.4 Added one public source fixture with an ASCII prefix, four sequential BOS tokens (128–131) carrying distinct integer payloads, and an ASCII suffix.
- [x] 1433.5 Asserted top-level node count/order, each independently decoded integer, and non-overlapping source spans across all BOS tokens and surrounding ASCII nodes.
- [ ] 1433.6 Run gofmt, full tests, retain 100% Lexer/Parser statement coverage.
- [ ] 1433.7 Verify hosted CI including Race, all Fuzz targets and Vet; repair evidence-backed failures.
- [ ] 1433.8 Update syntax matrix and development records with exact evidence; close only after hosted CI succeeds.

## Constraints
- Directly on `main`.
- Reuse existing endian-aware `bosParserSource` and `bosParserObject` helpers.
- No new test files; keep parser tests consolidated.
- No production changes unless the new integration test exposes a reproducible defect.
- Do not overstate the matrix as complete BOS conformance.

## Acceptance
- All four BOS token variants parse sequentially in one public source stream.
- Distinct integer payloads remain associated with their own BOS AST roots.
- ASCII prefix and suffix remain correctly ordered and source spans remain monotonic/non-overlapping.
- Full hosted CI passes for the source revision.
