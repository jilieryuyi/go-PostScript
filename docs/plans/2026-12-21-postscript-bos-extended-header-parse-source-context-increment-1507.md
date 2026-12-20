# Increment 1507 — BOS extended-header ParseSource context and count-boundary matrix

## Goal
Close the public API integration gap for Binary Object Sequence extended headers. Verify that ParseSource preserves the header-selected count width, handles both small and greater-than-255 extended counts, and materializes the same object order in all supported enclosing PostScript contexts.

## Baseline
- Increment 1506 source SHA: `80da3f6effb779d96df6a539c45b3a368065d39c`.
- CI #3778 (run `50670844725`) passed all workflow steps on that exact SHA.
- Existing `TestParseBOSSmallCountExtendedHeaderEndToEnd` exercises a small extended count through Lexer and Parser directly; this increment adds public `ParseSource` coverage across source contexts.

## Planned work
- [x] Inspect existing extended-header, BOS encoding, and ParseSource context tests to avoid duplicating direct lower-level coverage.
- [x] Added a single table-driven ParseSource test in `parser/parser_test.go` for normal header count 1, extended header count 1, and extended header count 256.
- [x] Ran each header case through BOS token types 128, 129, 130, and 131.
- [x] Ran each encoding/header case at top level and nested in an ASCII array, procedure, and dictionary value.
- [x] Asserted the BOS AST wrapper, exact number and order of Integer children, all Integer values, and exact BOS source byte spans.
- [x] Added malformed extended-header prefixes and invalid declared-size cases across the same contexts; asserted `*lexer.LexError`, no partial Program, and the exact BOS introducer position.
- [x] Kept all new tests in the existing `parser/parser_test.go`; no additional parser test file.
- [ ] Run focused tests and full hosted CI: gofmt, `go test ./...`, Lexer/Parser 100% statement-coverage gates, Race, all three Fuzz targets, and Vet.

## Acceptance criteria
- Normal and extended header forms are interpreted from the on-disk header marker, not inferred from decoded count magnitude.
- Small extended counts and extended counts above 255 preserve every root and its order through public ParseSource.
- All four BOS token variants behave consistently in top-level, array, procedure, and dictionary-value contexts.
- Malformed extended headers fail atomically with accurate lexical source positions.
- The final source SHA passes every hosted CI workflow step.

## Constraints
- Branch: `main` only.
- Consolidate tests in `parser/parser_test.go`; no new test file.
- No production changes unless a reproducible defect is demonstrated.
- Increment 1506 is considered complete only because CI #3778 passed all workflow steps.
- CI failures must be diagnosed from job logs and corrected before marking Increment 1507 complete.


## Implementation update — final hosted CI pending
- [x] Added both planned table-driven tests in the existing parser test file; no production changes.
- [x] CI formatting feedback was addressed: removed the extra blank line and aligned the context struct fields to gofmt.
- [x] Corrected the fixture so its binary integer bytes contain no CR/LF; this preserves the Lexer's physical line accounting and allows exact span assertions.
- [x] Final-source CI #3783: gofmt, `go test ./...`, Lexer/Parser coverage collection and both 100% coverage gates passed.
- [x] CI #3783 (run `50671550706`) passed Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup on exact source SHA `aab3272aad584eeb768d650939275840dfa0d1c7`.


## Completion
- [x] CI #3783 completed successfully on `aab3272aad584eeb768d650939275840dfa0d1c7`.
- [x] All planned positive and negative ParseSource matrices passed.
- [x] No production-code changes were required.
