# Increment 3569 — Hex, ASCII85 and token-span assertion audit

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Branch: main

## Scope

Assertion-level audit of ASCII-08, ASCII-09 and ASCII-12. Existing tests are sufficient for the reviewed requirements; no production change or duplicate test is justified.

## Findings

- Hex strings: `scanHexString` accepts exactly the six PostScript scanner whitespace bytes, ignores them between nibbles, pads an odd final nibble with zero, rejects non-hex bytes at their exact byte/line/column, and reports unterminated input from the opening delimiter. Tests include each whitespace byte, odd nibble across CRLF, exact raw token spelling and span.
- ASCII85: `validateASCII85` enforces the `!` through `u` alphabet, `z` only at tuple boundaries, five-digit unsigned 32-bit bounds, rejection of one-digit tails, and padded-range validation for 2–4 digit partial tuples. Scanner tests cover all six whitespace bytes, reject vertical tab and btoa-only `y`, and check opening-delimiter diagnostics and terminator/EOF cases.
- Token metadata: `token` preserves the exact source slice while `position` tracks byte offsets. Existing assertions cover ASCII, non-ASCII byte names, encoded string spellings, CRLF, opaque binary segments and Parser composite spans.
- Capacity calculations for ASCII85 are separately tested at synthetic overflow boundaries; this is an implementation safety boundary, not an additional language production.

## Evidence

- Source: `lexer/lexer.go` — `scanHexString`, `scanASCII85`, `validateASCII85`, `ascii85DecodedCapacity`, `token`, `position`, `advanceOpaque`.
- Tests in `lexer/lexer_test.go`: `TestLexHexStringsAcceptEveryPostScriptWhitespaceByte`, `TestLexHexErrorPositionAfterCRLF`, `TestLexHexStrings`, `TestLexHexErrorPointsAtInvalidByte`, `TestValidateASCII85Contract`, `TestLexASCII85AcceptsEveryPostScriptWhitespaceByte`, `TestLexASCII85RejectsOutOfRangeDigitsAndOverflowingTuples`, `TestLexASCII85PartialTupleBoundaries`, `TestLexASCII85RejectsVerticalTabAsWhitespace`, `TestLexASCII85ErrorsPointToOpeningDelimiter`, `TestLexTokenTextAndPositions`, `TestAdvanceOpaquePreservesCRLFAcrossSegments`.

## Result

- ASCII-08, ASCII-09 and ASCII-12: assertion audit complete; no demonstrated gap in the reviewed clauses.
- Reused consolidated Lexer and Parser test files; no new test files.
- User reported latest-main full `go test ./... -count=1 -v -timeout 300s` passed; accepted without rerunning. CI ignored.
- Overall LanguageLevel 3 parsing conformance remains open; this increment closes only its scoped audit.

## Next

Audit ASCII-06 numeric implementation-range policy and ASCII-11 structural delimiter pairing, then continue Parser/Binary Token/BOS normative reconciliation.