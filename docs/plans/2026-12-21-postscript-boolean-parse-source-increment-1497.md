# Increment 1497 — Boolean and null-like atom ParseSource integration

## Goal
Verify boolean literals and null-like name classification through the public ParseSource entry point, in all composite contexts, including ASCII and binary token encodings.

## Audit
- Lexer has dedicated boolean literal tests and binary Boolean primitive tests.
- Parser has direct token-stream Boolean coverage and BOS object materialization coverage, but the current ParseSource test inventory has no focused end-to-end boolean matrix asserting the same semantics across arrays, procedures, and dictionary values.
- The Fuzz seed `[true false null]` is not an assertion and does not establish the public API contract.
- Keep tests in `parser/parser_test.go`; reuse existing BOS test helpers and avoid duplicate Lexer-specific tests.

## Planned work
- [x] Archive this plan before implementation.
- [x] Confirmed ASCII `true` and `false` parse as Boolean atoms with bool values and non-executable semantics; `null` remains an ordinary executable name.
- [x] Exercised binary Boolean primitive tokens through ParseSource in array, procedure, and dictionary value contexts.
- [x] Confirmed BOS Type 4 is a distinct encoding from binary token 141; moved its public ParseSource coverage into Increment 1498 to keep this increment focused.
- [x] Asserted AST structure/order, token kind/value, executable attributes, raw token bytes, and exact source spans.
- [x] Hosted CI #3757 (run `50665723399`) passed all 20 steps on corrected source SHA `98a9d7e9a408a5dd62fa4e16b41cd8e1fb47b68b`: gofmt, full tests, both 100% coverage gates, Race, all three Fuzz targets, Vet, artifacts, and cleanup.
- [x] Archived completion after all CI steps succeeded.

## Acceptance criteria
The public ParseSource API preserves boolean values and non-executable semantics across all three composite contexts for each supported encoding; null-like text follows the exact established lexical classification. CI passes completely.

## Constraints
- Branch: `main` only.
- Tests stay grouped in `parser/parser_test.go`.
- No production changes unless a reproducible defect is found.
- No invented Null syntax; assert only the behavior supported by the Lexer contract.

## Formatting correction
- CI #3756 (run `50665640894`) failed the gofmt gate because an extra blank line preceded the new test; the test step was skipped.
- Removed the extra blank line in commit `98a9d7e9a408a5dd62fa4e16b41cd8e1fb47b68b`.
- Replacement CI #3757 (run `50665723399`) completed successfully on corrected source SHA `98a9d7e9a408a5dd62fa4e16b41cd8e1fb47b68b`; all 20 job steps passed.
