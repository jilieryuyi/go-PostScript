# Increment 1508 — BOS maximum extended count and zero-count ParseSource boundaries

## Goal
Close the public ParseSource integration gap at both ends of the extended BOS top-level object count: the maximum representable count (65,535) and the reserved zero count in an extended header.

## Baseline
- Increment 1507 source SHA: `aab3272aad584eeb768d650939275840dfa0d1c7`.
- CI #3783 (run `50671550706`) passed all workflow steps on that exact source SHA.
- Public ParseSource already covers normal count 1, extended small count 1, and extended count 256 in all four BOS token variants and four source contexts.

## Planned work
- [x] Inspect existing BOS count boundary and ParseSource integration tests to avoid duplicating lower-level Lexer/Parser coverage.
- [ ] Add a table-driven public ParseSource test for extended top-level count 65,535 across token types 128, 129, 130, and 131.
- [ ] Assert all 65,535 children are materialized in order as Integer atoms and verify the exact BOS source span.
- [ ] Construct fixture integer bytes without CR/LF so binary payload line accounting remains deterministic.
- [ ] Add public ParseSource rejection cases for extended count zero across all four token variants and top-level, array, procedure, and dictionary-value contexts.
- [ ] Assert `*lexer.LexError`, no partial Program, and the exact BOS introducer position for every zero-count case.
- [ ] Keep all tests in the existing `parser/parser_test.go`; do not add another parser test file.
- [ ] Run focused tests and full hosted CI: gofmt, `go test ./...`, Lexer/Parser 100% statement-coverage gates, Race, all three Fuzz targets, and Vet.

## Acceptance criteria
- Extended count 65,535 is accepted and all top-level objects are materialized in original order.
- Extended count zero is rejected consistently by the public ParseSource API.
- All four BOS byte-order/native-real token variants behave consistently.
- Binary fixture bytes do not alter physical line accounting.
- All tests remain consolidated in `parser/parser_test.go`.
- Final source SHA passes every hosted CI step.

## Constraints
- Branch: `main` only.
- No new parser test file.
- No production-code changes unless a reproducible defect is demonstrated.
- CI failures must be diagnosed and fixed before marking Increment 1508 complete.
