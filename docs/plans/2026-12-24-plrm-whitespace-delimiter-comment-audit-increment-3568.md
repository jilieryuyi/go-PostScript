# Increment 3568 — PLRM §3.2.2 whitespace, delimiters and comments assertion audit

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Branch: main

## Scope

Assertion-level audit of ASCII-01 through ASCII-03. No production changes or new tests were warranted.

## Findings

- ASCII-01: `isWhite` accepts exactly NUL, HT, LF, FF, CR and SPACE. Existing consolidated tests assert each byte separates tokens and checks the following token's byte offset/line/column. VT, DEL and 0xA0 are explicit negative controls and remain name data rather than whitespace.
- Line accounting is verified for LF, CR and CRLF. Opaque binary payload advancement has dedicated split-boundary cases for CR/LF across separately consumed segments, including CRLF wholly inside payload and CR at a payload boundary.
- ASCII-02: the delimiter set is exactly `()<>[]{}/%`. All ten bytes are tested as terminators for literal names and for executable and immediately-evaluated names. Empty names, adjacent compound delimiters and source spans are also asserted.
- High-bit bytes are retained verbatim in executable, literal and immediately-evaluated names; tests assert byte-oriented offsets rather than Unicode rune counts.
- The exhaustive top-level byte-dispatch test checks all 256 possible byte values, including whitespace, binary introducers, structural delimiters and ordinary name bytes.
- ASCII-03: comments terminate at CR, LF, CRLF and FF. Tests assert the following token's exact position, CR-only repeated comment behavior, token separation, and comments ending at EOF without manufacturing tokens.

## Evidence

- Source: `lexer/lexer.go` — `isWhite`, `isDelimiterOrSpace`, `advance`, `skipSpaceAndComments`, `scanWord`, `scanName`.
- Tests in `lexer/lexer_test.go`: `TestLexAllWhitespaceAndCommentLineEndings`, `TestLexCRLFPositionAndOffsets`, `TestAdvanceOpaquePreservesCRLFAcrossSegments`, `TestLexFormFeedTerminatesComment`, `TestLexCommentSeparatesAdjacentTokens`, `TestLexCROnlyCommentAndPosition`, `TestLexEveryDelimiterTerminatesLiteralName`, `TestLexExecutableNameKindsStopAtEveryDelimiter`, `TestLexNameDelimiterBoundaries`, `TestLexNamesPreserveNonASCIIBytesAndBytePositions`, `TestLexTopLevelByteDispatchExhaustive`.

## Result

- ASCII-01, ASCII-02 and ASCII-03: assertion audit complete; no demonstrated gap.
- Reused existing `lexer/lexer_test.go`; no new files and no redundant tests.
- User reported `go test ./... -count=1 -v -timeout 300s` passed on latest main. Accepted without rerunning; CI ignored.
- This closes only this increment's scoped audit and does not establish overall PLRM 100% conformance.

## Next

Continue Increment 3566 with ASCII-06, ASCII-08, ASCII-09, ASCII-11 and ASCII-12 residual assertion checks, then reconcile Parser, Binary Token and BOS rows with their normative clauses and evidence gaps.
