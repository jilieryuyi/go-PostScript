# Increment 1430 — End-to-end ParseSource mixed ASCII/binary programs

Date: 2026-12-20
Branch: `main`

## Goal
Add public-API integration regressions for mixed ASCII and binary PostScript source streams. Existing Lexer and Parser unit tests cover binary formats individually; this increment checks that `ParseSource` composes the scanner and parser correctly when ordinary ASCII objects surround a Binary Object Sequence or a binary integer token.

## Planned work
- [x] 1430.1 Inspect current Lexer/Parser binary coverage and identify the gap: binary records are well-tested in isolation, while representative public `ParseSource` mixed-stream integration is not explicit.
- [x] 1430.2 Keep tests in the existing `parser/parser_test.go`; no new test file.
- [x] 1430.3 Added a mixed ASCII + Binary Object Sequence + ASCII source case; asserts root ordering, one-element array structure, and decoded integer payload.
- [x] 1430.4 Added a mixed ASCII + binary integer token + ASCII source case; asserts root ordering and decoded integer value.
- [x] 1430.5 Asserted strictly increasing source byte offsets across the leading ASCII token, opaque binary token/sequence, and trailing ASCII token.
- [x] 1430.6 CI #3613 passed gofmt, full tests, and the 100% Lexer/Parser statement coverage gate.
- [x] 1430.7 CI #3613 passed Race, all three configured Fuzz targets, and Vet; no regressions found.
- [x] 1430.8 Updated syntax matrix and development plan/status/log with CI #3613 evidence; increment closed.

## Constraints
- Directly on `main`.
- No production changes unless an integration regression demonstrates a real defect.
- Keep module tests grouped in `parser/parser_test.go`.
- Do not equate successful decoding of these two forms with complete binary encoding conformance.

## Acceptance
- Both mixed streams parse through `ParseSource` and preserve ASCII/Binary/ASCII object order.
- Binary payloads do not leak into adjacent ASCII tokens.
- All required CI checks pass for the source revision before marking validation complete.
