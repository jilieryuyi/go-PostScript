# Increment 1510 — Verify executable-attribute semantics for every defined BOS object type

## Goal
Verify that the BOS executable attribute is interpreted according to object type, not blindly copied to every AST node. In particular, ordinary names (type 3) and strings (type 5) carry executable state, array references (type 9) preserve it on the composite node, immediately evaluated names (type 6) remain immediately evaluated independent of the attribute bit, and primitive atoms ignore it.

## Baseline
- Increment 1509 is complete.
- CI #3787 (run `50672743180`) passed every workflow step on source SHA `f23a6c8105d02aff9466055fcf3812da721df55b`.
- Existing ParseSource BOS tests cover many primitive values and some executable=false cases, but do not provide one complete defined-type × executable-bit semantic matrix.
- Decoder-defined object types are 0–6, 9, and 10.

## Planned work
- [x] Audit parser materialization semantics for object types 0–6, 9, and 10.
- [x] Add one table-driven ParseSource test in `parser/parser_test.go` covering all nine defined object types with executable bit off/on.
- [x] Cover all four BOS encodings (128–131).
- [x] Cover top-level, array, procedure, and dictionary-value source contexts.
- [x] Assert token kind, AST node kind, token value, and effective `Node.Executable` semantics for each type.
- [x] Keep tests in the existing parser test file; no new test file and no production changes unless a reproducible defect is found.
- [x] Run focused tests and all hosted CI gates on the final source SHA.

## Acceptance criteria
- All defined object types have an explicit executable-bit expectation in the test table.
- Name/string/array semantics are preserved; ignored attribute bits do not accidentally mark primitive atoms executable.
- All four BOS encodings and all four source contexts produce equivalent AST semantics.
- Tests remain consolidated in `parser/parser_test.go`.
- Final hosted CI passes gofmt, full tests, Lexer/Parser 100% statement coverage, Race, all three Fuzz targets, and Vet.

## Constraints
- Branch: `main` only.
- No new parser test file.
- No production-code changes absent a demonstrated defect.
- CI failures must be diagnosed and fixed before marking Increment 1510 complete.


## CI completion
- [x] CI #3792 (run `50673676534`) passed every workflow step on source SHA `5f77e2bf33fbb29fb760f5600485eb22f1bd40d5`.
