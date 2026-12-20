# Increment 1506 — BOS invalid object-record fields through ParseSource

## Goal
Strengthen public ParseSource integration coverage for malformed BOS object records. Verify reserved/unused fields and undefined object types are rejected atomically and diagnosed at the BOS introducer for all four BOS byte-order/native-real variants and supported composite contexts.

## Planned work
- [x] Inspected existing Lexer and Parser malformed-record tests to avoid duplicating narrow lower-level coverage.
- [x] Added one consolidated table-driven ParseSource test to `parser/parser_test.go` covering malformed null, integer, boolean, mark, undefined-type records, and nonzero unused tag bytes on subsidiary records.
- [x] Covered BOS token types 128–131 and top-level, array, procedure, and dictionary-value contexts.
- [x] Asserted each malformed input returns an error, no partial Program, a `*lexer.LexError`, a non-empty diagnostic containing the expected field-specific message, and the exact BOS introducer Position.
- [x] Preserved existing valid record encodings and ensure malformed subsidiary records are checked even when not directly referenced by the top-level object.
- [x] Kept tests grouped in `parser/parser_test.go`; no new test file and no production changes unless a reproducible defect is found.
- [ ] Run focused tests and full hosted CI: gofmt, `go test ./...`, Lexer/Parser 100% statement coverage gates, Race, all three Fuzz targets, and Vet.

## Acceptance criteria
All malformed record variants are rejected consistently by ParseSource across all four BOS encodings and four source contexts. No partial AST escapes. Full hosted CI passes on the final source SHA.

## Constraints
- Branch: `main` only.
- Tests consolidated in `parser/parser_test.go`.
- CI failures must be diagnosed from logs and corrected before marking the increment complete.

## Baseline
- Increment 1505 source SHA: `275971ac9c5fd82a91dcaffa099e4d4f111d7028`.
- CI #3776 (run `50670499594`) passed all workflow steps on that exact source SHA.


## Implementation update — hosted CI pending
- [x] Added `TestParseSourceBOSRejectsInvalidObjectRecordFieldsAcrossContexts` in `parser/parser_test.go`.
- [x] Covered null unused fields, integer unused length, out-of-range boolean, mark unused fields, undefined object type, and nonzero tag byte in a subsidiary record.
- [x] Matrix spans token types 128–131 and top-level, array, procedure, and dictionary-value contexts.
- [x] Verifies no partial Program, `*lexer.LexError`, field-specific diagnostic, and exact BOS introducer position.
- [x] No production-code changes and no new test files.
- [x] EOF normalized to exactly one final newline in commit `80da3f6effb779d96df6a539c45b3a368065d39c`.
- [ ] Full hosted CI pending.
