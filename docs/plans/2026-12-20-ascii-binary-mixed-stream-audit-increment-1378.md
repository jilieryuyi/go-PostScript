# Increment 1378 — ASCII/binary mixed-stream lexical boundary audit

Date: 2026-12-20
Branch: `main`
Source baseline: current `main` at audit start; no Go source edits planned unless a reproducible PLRM violation is found.

## Objective

Audit how the Lexer composes ASCII PostScript syntax with binary tokens (PLRM Third Edition §3.14.1–§3.14.2 and §3.2), with emphasis on the boundary between bytes 128–159, ASCII names, comments, strings, and consecutive opaque payloads.

Normative reference: Adobe PLRM Third Edition, §3.2 and §3.14.1–§3.14.2:
https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1378.1 | Trace Next/scanWord/scanName binary introducer handling for bytes 128–159 | [x] Complete — Next dispatches introducers; ASCII word and prefixed-name scanners stop before them |
| 1378.2 | Verify introducers are data inside parenthesized strings and comments, with comments ending only at PostScript line terminators | [x] Complete — existing mixed-context and full introducer-in-comment tests cover these cases |
| 1378.3 | Verify all other high bytes remain name data and escaped names preserve delimiter-byte encoding | [x] Complete — existing exhaustive 0xA0–0xFF and #xx tests reviewed |
| 1378.4 | Verify opaque binary payloads, consecutive tokens, CR/LF/CRLF positions and trailing ASCII token continuity | [x] Complete — existing truncation/continuity, CRLF and source-span tests reviewed |
| 1378.5 | Audit reserved/unassigned introducers and malformed binary token prefixes | [x] Complete — 150–159 explicit rejection and proper-prefix tests present |
| 1378.6 | Add only confirmed regression tests to existing `lexer/lexer_test.go`; avoid new test files | [x] Complete — no new mixed-stream conformance gap established; no speculative additions |
| 1378.7 | Run tests and full CI; inspect all final steps | [ ] Pending — local clone attempt blocked by unavailable DNS; hosted CI #3539 remains queued |
| 1378.8 | Archive spec-to-test evidence in syntax support and cumulative development records | [x] Complete — evidence map and validation limitation recorded |

## Evidence map

- `TestLexMixedASCIIAndBinaryToken`
- `TestLexMixedASCIIAndBinaryEncodingContexts`
- `TestLexCommentSkipsBinaryTokenBytesAndTerminatesAtFormFeed`
- `TestLexBinaryTokenTerminatesPrecedingASCIIName`
- `TestLexBinaryTokenTerminatesPrefixedNames`
- `TestLexEscapedNamesTerminateAtBinaryToken`
- `TestLexMalformedNameEscapeBeforeBinaryToken`
- `TestLexHighBytesOutsideBinaryTokenRangeRemainNameBytes`
- `TestLexerEveryBinaryIntroducerTerminatesWordAndName`
- `TestLexBinaryTokensRejectEveryProperPrefix`
- `TestLexBinaryTokenTruncationAndStreamContinuity`
- `TestLexConsecutiveBinaryTokensAfterPayloadCRLFBoundary`

## Audit conclusion

The reviewed dispatch and boundary handling are consistent with the mixed ASCII/binary token model. Bytes 128–159 are treated as binary-token introducers at token boundaries, are not swallowed by adjacent ASCII names, and remain ordinary payload/comment data in their respective lexical contexts. Bytes outside that introducer interval retain byte-oriented name behavior. No concrete defect was established, so no source patch or redundant test was added.

## Guardrails

- Direct commits to `main` only; no feature branches.
- Keep lexer tests grouped in `lexer/lexer_test.go`.
- Do not claim local test execution: the container could not resolve github.com during the attempted shallow clone.
- Do not push source while CI #3539 is pending because workflow concurrency cancels older runs.
- Statement coverage is not a substitute for PLRM conformance.
