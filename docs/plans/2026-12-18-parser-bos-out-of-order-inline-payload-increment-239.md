# Increment 239 — out-of-order BOS inline payload offsets

## Goal
Verify that BOS string payload offsets may appear in a different order from their object records, while Parser preserves top-level AST order and exact byte content.

## Planned work
- [ ] Review current ParseSource inline-payload integration test and lower-level BOS offset validation coverage.
- [ ] Add a public ParseSource test with two Type 5 records whose payload offsets are deliberately reversed relative to record order.
- [ ] Assert AST order, exact string values, token kinds, and literal execution attributes.
- [ ] Keep test in `parser/parser_test.go`; no production changes or extra test file unless a defect is exposed.
- [ ] Update plan, development plan/status/log, and Parser coverage.
- [ ] Check CI status and state runtime-validation limitations accurately.

## Status
In progress.
