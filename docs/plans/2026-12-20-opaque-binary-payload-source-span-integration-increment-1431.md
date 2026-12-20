# Increment 1431 — Opaque binary payload source-span integration

Date: 2026-12-20
Branch: `main`

## Goal
Strengthen public `ParseSource` integration coverage for byte-accurate token spans and physical line/column accounting across opaque binary payloads. Existing binary scanner tests cover CR/LF accounting and the previous increment covers object order, but mixed-stream integration should assert both sides of every binary span and prove delimiter/high-bit bytes inside a binary string remain payload.

## Planned work
- [x] 1431.1 Confirm CI #3613 passed the full suite, 100% Lexer/Parser statement coverage, Race, all Fuzz targets and Vet for Increment 1430.
- [x] 1431.2 Inspect `scanBinary` / `advanceOpaque` and existing parser integration tests; identify the missing assertion layer: exact End offsets and a public API binary-string payload containing delimiters, CRLF and high bytes.
- [x] 1431.3 Keep additions in the existing `parser/parser_test.go`; no new test file.
- [x] 1431.4 Added non-overlapping source-span assertions for the leading ASCII token, BOS token, and trailing ASCII token.
- [x] 1431.5 Added binary integer End-offset assertion against the following ASCII token start.
- [x] 1431.6 Added a binary string case with delimiters, comment marker, slash, CRLF and high-bit bytes; asserts exact payload, end offset/line/column, and following ASCII token start position.
- [x] CI #3614 completed gofmt, full tests, and retained 100% Lexer/Parser statement coverage.
- [x] CI #3614 (run `50612537867`, source SHA `a99bff45fda2e8c4b20f9fe2ba196273b8a3249c`) completed successfully: gofmt, full tests, 100% Lexer/Parser statement coverage and gate, Race, all three Fuzz targets, and Vet.
- [x] Updated syntax matrix and development plan/status/log with CI #3614 evidence; increment closed.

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
