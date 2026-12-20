# Increment 1431 — Opaque binary payload source-span integration

Date: 2026-12-20
Branch: `main`

## Goal
Strengthen public `ParseSource` integration coverage for byte-accurate token spans and physical line/column accounting across opaque binary payloads. Existing binary scanner tests cover CR/LF accounting and the previous increment covers object order, but mixed-stream integration should assert both sides of every binary span and prove delimiter/high-bit bytes inside a binary string remain payload.

## Planned work
- [x] 1431.1 Confirm CI #3613 passed the full suite, 100% Lexer/Parser statement coverage, Race, all Fuzz targets and Vet for Increment 1430.
- [x] 1431.2 Inspect `scanBinary` / `advanceOpaque` and existing parser integration tests; identify the missing assertion layer: exact End offsets and a public API binary-string payload containing delimiters, CRLF and high bytes.
- [x] 1431.3 Keep additions in the existing `parser/parser_test.go`; no new test file.
- [ ] 1431.4 Assert leading token End, BOS token Start/End, and trailing token Start form non-overlapping source spans.
- [ ] 1431.5 Assert binary integer token End offset separates it from following ASCII.
- [ ] 1431.6 Add a binary string integration case whose payload contains PostScript delimiters, comment marker, slash, CRLF and high-bit bytes; assert exact payload, token End position and following ASCII token line/column.
- [ ] 1431.7 Run gofmt, full tests, retain 100% Lexer/Parser statement coverage.
- [ ] 1431.8 Verify hosted CI including Race, all Fuzz targets and Vet; repair evidence-backed failures.
- [ ] 1431.9 Update syntax matrix and development records with evidence; mark completed only after hosted CI succeeds.

## Constraints
- Directly on `main`.
- No production changes unless tests expose a concrete defect.
- Keep parser tests together in `parser/parser_test.go`.
- Distinguish byte offsets from line/column positions; opaque binary payload bytes remain data and must not be tokenized as source delimiters.
- Do not claim complete mixed-encoding conformance from these representative tests.

## Acceptance
- Mixed ASCII/BOS and ASCII/binary-integer tests assert non-overlapping source spans.
- Binary string payload preserves all bytes verbatim, including CRLF and bytes in the binary token-introducer range.
- Following ASCII token has the expected byte offset and physical line/column.
- All required CI steps pass for the source revision.
