# Increment 1385 — PLRM name-token and delimiter-boundary audit

Date: 2026-12-20
Branch: `main`
Scope: PLRM §3.2 name objects, literal/immediately-evaluated name prefixes, #xx escapes, delimiter termination and binary-token introducers.

## Goals

1. Verify regular, literal and immediately evaluated name scanning, including empty names and delimiter boundaries.
2. Verify #xx decoding for all byte values, malformed/incomplete escapes, and delimiter bytes encoded inside names.
3. Verify scanner termination on PostScript whitespace, delimiters and binary token introducers without consuming the following token.
4. Verify malformed numeric-looking words and malformed name escapes follow the documented recovery policy without corrupting subsequent token positions.
5. Reuse the consolidated Lexer test suite; do not create additional test files.

## Incremental checklist

| Item | Work | Status |
|---|---|---|
| 1385.1 | Map name grammar, prefixes, delimiters and #xx decoding to scanner code | [x] Completed — reviewed `scanWord`, `scanName`, `decodeName`, `isDelimiterOrSpace`, and binary introducer handling. |
| 1385.2 | Inventory regular/literal/empty/immediately-evaluated name tests | [x] Completed — existing tests cover empty names, immediate evaluation, token text, and delimiter boundaries. |
| 1385.3 | Verify escape-byte and malformed-escape coverage | [x] Completed — existing tests exhaust all 256 encoded byte values, delimiter encodings, incomplete escapes, malformed escapes and token-start error positions. |
| 1385.4 | Verify token boundary and recovery coverage | [x] Completed — existing tests cover every delimiter boundary, binary introducers, high bytes outside the introducer range, malformed name escapes before binary tokens, and malformed numeric-looking words. |
| 1385.5 | Apply evidence-backed fixes and add regression tests if required | [x] Completed — no uncovered grammar boundary or reproducible defect identified; no duplicate tests or speculative source edits. |
| 1385.6 | Validate source with CI, race, coverage, fuzz and vet | [ ] Pending — rechecked during this increment: run #3541 remains queued and its `test` job remains queued. |

## Evidence

Production:
- `lexer/lexer.go`: `scanWord`, `scanName`, `decodeName`, `isDelimiterOrSpace`, `isBinaryTokenIntroducer`.

Existing consolidated tests in `lexer/lexer_test.go`:
- `TestLexRadixAndNames`, `TestLexNameEscapes`, `TestLexEmptyAndImmediatelyEvaluatedNames`, `TestImmediatelyEvaluatedNameTokenText`.
- `TestLexDelimiterBoundariesInsideNames`, `TestLexNameDelimiterBoundaries`, `TestLexNameEscapesDecodeEveryByteValue`, `TestLexNameEscapesCanEncodeDelimiterBytes`, `TestLexNameEscapeErrorsReportTokenStart`, `TestDecodeNameRejectsIncompleteEscapes`.
- `TestLexerEveryBinaryIntroducerTerminatesWordAndName`, `TestLexBinaryTokenIntroducersTerminateASCIIWordsAndNames`, `TestLexHighBytesOutsideBinaryTokenRangeRemainNameBytes`, `TestLexEscapedNamesTerminateAtBinaryToken`, `TestLexMalformedNameEscapeBeforeBinaryToken`.
- `TestLexRejectsMalformedNamesAndEncodedStrings`, `TestLexPreservesMalformedRadixCandidatesAsNames`, and `TestLexPLRMNumericLookalikesRemainNames`.

The test inventory shows these normative and boundary cases are already represented in the single Lexer test file. No additional tests were added.

## CI status dependency

- Run #3541 / ID `50596740286` targets source SHA `3c271215d7bac0bf541776b97cf66fdc3c9ca315`.
- Its last checked status was `queued`; the `test` job was also queued.
- This plan must not claim source validation passed until a terminal successful run covers the current source.
- Documentation-only commits do not trigger the workflow's Go-source path filters.

## Guardrails

- Work directly on `main`.
- Keep Lexer tests together in `lexer/lexer_test.go`.
- No speculative changes; preserve explicit error recovery and token boundary behavior.
- Mark CI complete only with a verifiable run URL and conclusion.

## Incremental archive update

- Audit checklist items 1385.1–1385.5 completed from source/test inspection.
- No source changes were warranted; all related Lexer tests remain in `lexer/lexer_test.go`.
- CI #3541 was rechecked and is still queued. This is an outstanding validation dependency, not a pass.
