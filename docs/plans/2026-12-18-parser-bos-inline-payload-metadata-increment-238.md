# Increment 238 — BOS inline payload metadata through ParseSource

## Goal
Add an end-to-end regression test that proves BOS inline name/string offsets and byte lengths survive binary decoding and AST construction, including multibyte UTF-8 payloads.

## Planned work
- [ ] Review current direct Parser metadata tests and Lexer record decoding to avoid duplicating unit-level coverage.
- [ ] Build one normal BOS source with a Type 3 inline UTF-8 name and a Type 5 inline UTF-8 string, using explicit payload offsets and byte lengths.
- [ ] Parse through `ParseSource`; assert both AST token kinds, exact values, and source positions / execution attributes.
- [ ] Keep test in `parser/parser_test.go`; no production change or additional test file unless a real defect is exposed.
- [ ] Update plan, development plan/status/log, and Parser coverage.
- [ ] Check available CI status and report validation accurately.

## Status
In progress.
