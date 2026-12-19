# Increment 833 — Escaped-name arbitrary-byte round-trip fuzzing

Date: 2026-12-19  
Branch: `main`  
Status: **In progress**

## Goal

Strengthen the Parser's public `ParseSource` path for escaped PostScript name bytes, including every byte value from `0x00` through `0xFF`.

## Plan

- [x] Add `FuzzParserEscapedNameByteRoundTrip` to the existing `parser/parser_test.go`; do not create a new test file.
- [x] Encode fuzz bytes as `#XX` name escapes and parse the generated literal name through `ParseSource`.
- [x] Assert decoded byte-for-byte value, LiteralName token kind, original source spelling, AST placement, and exact source span.
- [ ] Run gofmt, focused fuzz seeds, `go test ./...`, race tests, vet, and the independent Lexer/Parser coverage gate where an executable Go environment is available.
- [ ] Record actual command outcomes; never mark unexecuted checks as passed.
- [ ] Update `docs/DEVELOPMENT_PLAN.md`, `docs/DEVELOPMENT_STATUS.md`, `docs/DEVELOPMENT_LOG.md`, and `docs/PARSER_COVERAGE.md` incrementally.

## Acceptance

- Arbitrary byte payloads round-trip through escaped-name parsing without loss or source-span drift.
- Tests remain grouped in the existing Parser module test file.
- CI failures with missing runner steps/logs are recorded as infrastructure-unverified and do not block subsequent development.
