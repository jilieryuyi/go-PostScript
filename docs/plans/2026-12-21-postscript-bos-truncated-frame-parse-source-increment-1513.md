# Increment 1513 — BOS truncated-frame rejection through ParseSource

## Goal
Audit and strengthen the public `ParseSource` contract for malformed/truncated Binary Object Sequence (BOS) frames. Malformed binary input must return a positioned `*lexer.LexError` and never expose a partial `Program`.

## Audit results
- [x] Normal and extended header truncation boundaries are already covered in Lexer and ParseSource tests.
- [x] Fixed-size object-record truncation is covered across all four BOS encodings and enclosing contexts.
- [x] Extended header invalid lengths and zero extended count are covered.
- [x] Invalid object scalar fields, undefined types, and subsidiary record tags are covered.
- [ ] Public ParseSource coverage for malformed Name/String character-data ranges and overlap with object-record bytes is still missing; add one compact table-driven matrix to existing `parser/parser_test.go`.
- [ ] Re-run full quality gates after the regression matrix is added.

## Scope
- Exercise Name and String offsets outside the declared BOS payload, ranges crossing the payload boundary, and offsets aliasing object-record bytes.
- Cover BOS token variants 128–131 and top-level, array, procedure, and dictionary-value contexts.
- Assert positioned `*lexer.LexError`, non-empty diagnostic, and atomic ParseSource failure.
- Reuse helpers and consolidate cases in `parser/parser_test.go`; no new test file.
- Change production code only if a reproducible defect is found.

## Acceptance criteria
- [ ] Missing malformed character-data matrix added without duplicate cases.
- [ ] `gofmt` clean and `go test ./...` passes.
- [ ] Lexer and Parser statement coverage each remain 100.0%.
- [ ] `go test -race ./...`, all three configured fuzz targets, and `go vet ./...` pass.
- [ ] Hosted CI passes on the exact final source SHA.

## CI baseline
- CI #3796 passed all workflow steps on source SHA `ab5837365df04e877cb5904633f5d1a5182d9bc1`, including gofmt, full tests, 100% Lexer/Parser statement coverage, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.
- The current main HEAD includes the plan/log archive commit `c866b73f330141927d0103df5305e359cca4e2cf`; no source change has been made since the CI-tested source SHA.

## Status
IN PROGRESS — audit complete; add the missing ParseSource character-data boundary matrix next.
