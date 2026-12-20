# Increment 1509 — Reject every undefined BOS object type through ParseSource

## Goal
Complete the public ParseSource integration matrix for the BOS object-type namespace. The decoder accepts defined object codes 0–6, 9, and 10; every other 7-bit code must be rejected with a stable lexical diagnostic before any partial Program is returned.

## Baseline
- Increment 1508 source SHA: `948584e17cc48512ccbd1fdc3f9560a2305038a6`.
- CI #3785 (run `50672030267`) passed every workflow step on that exact source SHA.
- Existing public ParseSource malformed-record coverage includes undefined type code 7 only. Direct parser tests cover selected reserved object types, but the full undefined 7-bit type-code range is not exercised through the public source API.
- Defined BOS object codes are 0, 1, 2, 3, 4, 5, 6, 9, and 10.

## Planned work
- [x] Audit the BOS decoder's complete object-type switch and existing ParseSource rejection coverage.
- [x] Add one consolidated table-driven test in `parser/parser_test.go` for all 119 undefined object type codes 7, 8, and 11–127.
- [x] Exercise both executable-attribute states (high bit clear/set) for each undefined 7-bit type code.
- [x] Cover all four BOS sequence encodings (128–131) and top-level, array, procedure, and dictionary-value contexts.
- [x] Assert `*lexer.LexError`, exact type-code diagnostic, no partial Program, and exact BOS introducer position.
- [x] Keep the tests in the existing parser test file; no new test file and no production changes unless a reproducible defect is found.
- [x] Run focused tests and all hosted CI gates on the final source SHA.

## Acceptance criteria
- Every undefined object type code in the 7-bit namespace is rejected consistently through public ParseSource.
- The executable attribute does not change object-type validity.
- All four BOS encoding variants and all four source contexts report the same type-specific diagnostic.
- No partial Program is returned for any malformed record.
- Tests remain grouped in `parser/parser_test.go`.
- Final hosted CI passes gofmt, full tests, Lexer/Parser 100% coverage, Race, all three Fuzz targets, and Vet.

## Constraints
- Branch: `main` only.
- No new parser test file.
- No production-code changes absent a demonstrated defect.
- CI failures must be diagnosed and fixed before marking Increment 1509 complete.

 
## CI completion
- [x] CI #3787 (run `50672743180`) passed every workflow step on corrected source SHA `f23a6c8105d02aff9466055fcf3812da721df55b`.
