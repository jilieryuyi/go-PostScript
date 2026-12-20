# Increment 1511 — Verify BOS tag metadata through public ParseSource

## Goal
Verify public ParseSource preserves the sequence-level BOS tag from the first object record and rejects non-zero tag bytes in subsequent object records. Existing tag-preservation coverage currently exercises Lexer + Parser directly, leaving the public source API integration path less explicit.

## Baseline
- Increment 1510 is complete.
- CI #3792 (run `50673676534`) passed all workflow steps on source SHA `5f77e2bf33fbb29fb760f5600485eb22f1bd40d5`.
- Existing `TestParseBinaryObjectSequencePreservesTagMetadata` checks tag preservation through Lexer + Parser; it does not call ParseSource.
- Decoder behavior: first record byte 1 is the sequence tag; every subsequent record must have zero in that reserved byte.

## Planned work
- [x] Audit existing tag tests and decoder behavior.
- [x] Add a ParseSource table test verifying first-record tag metadata for BOS encodings 128–131 and representative byte values.
- [x] Cover top-level, array, procedure, and dictionary-value contexts; verify tag, token type, root span, and decoded object value.
- [x] Add malformed subsidiary-record tag rejection through ParseSource across all four encodings and contexts.
- [x] Assert LexError type, diagnostic, no partial Program, and exact BOS introducer position for malformed records.
- [x] Keep tests in `parser/parser_test.go`; no new test file and no production changes absent a demonstrated defect.
- [x] Complete all hosted CI gates on final source SHA.

## Acceptance criteria
- Public ParseSource retains the first record's tag for every BOS token variant.
- Subsequent records with non-zero reserved tag bytes are rejected atomically and consistently.
- Source positions remain anchored at the BOS introducer.
- Tests stay consolidated in `parser/parser_test.go`.
- Final hosted CI passes gofmt, full tests, Lexer/Parser 100% coverage, Race, all three Fuzz targets, and Vet.

## Constraints
- Branch: `main` only.
- No new parser test file.
- No production changes absent a reproducible defect.
- CI failures must be diagnosed and fixed before marking Increment 1511 complete.


## CI completion
- [x] CI #3794 (run `50674254355`) passed every workflow step on corrected source SHA `def385674029d110078ca11f14f23bd0f9a397bc`.
