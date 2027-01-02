# Increment 1388 — PLRM binary scalar-token and homogeneous-array audit

Date: 2026-12-20
Branch: `main`
Scope: PLRM binary token encodings 132–149 and reserved/unassigned introducers 150–159; signed integer, fixed-point, IEEE/native real, boolean, string, system-name, and homogeneous numeric-array semantics.

## Goals

1. Verify endian selection and signed interpretation for 8/16/32-bit integer forms.
2. Verify fixed-point representation classes, scale limits, signed extrema, and scale-zero integer classification.
3. Verify IEEE-754 byte order and native-endian behavior for standalone and homogeneous real values.
4. Verify boolean validity, short/long string lengths, and opaque payload cursor accounting.
5. Verify system-name resolver behavior and unsupported/reserved token diagnostics.
6. Verify homogeneous-array count multiplication and truncation guards.
7. Keep all related tests consolidated in `lexer/lexer_test.go`.

## Incremental checklist

| Item | Work | Status |
|---|---|---|
| 1388.1 | Map binary token codes 132–149 to decoder branches | [x] Completed — reviewed `lexer/binary.go` `scanBinary`, including integer, fixed-point, real, boolean, string, name, unsupported user-name, and homogeneous-array cases. |
| 1388.2 | Inventory integer/fixed-point/real representation tests | [x] Completed — tests cover signed integer boundaries, endian variants, all fixed-point representation classes and scale boundaries, IEEE bit patterns, and native-endian real behavior. |
| 1388.3 | Inventory boolean/string/name and reserved token tests | [x] Completed — tests cover both boolean values, invalid booleans, short and long strings, system-name resolution, unsupported 147/148, and all unassigned 150–159 codes. |
| 1388.4 | Verify homogeneous-array representation/count/truncation guards | [x] Completed — tests cover every assigned representation, reserved representations, empty arrays, count bounds, truncated headers/payloads, and IEEE patterns. |
| 1388.5 | Verify opaque payload positions and recovery after malformed binary tokens | [x] Completed — tests cover CRLF accounting, token boundaries, deterministic next-token state, every proper prefix, and fuzzed truncation/bounds. |
| 1388.6 | Apply evidence-backed fixes and add regression tests if required | [x] Completed — no reproducible decoder defect or uncovered normative branch identified; no speculative code changes. |
| 1388.7 | Validate source with CI, full tests, coverage, race, fuzz and vet | [ ] Pending — latest recheck: run #3543 status `pending`, conclusion `null`; job state `queued`. |

## Evidence

Production implementation:
- `lexer/binary.go`: `scanBinary`, `advanceOpaque`, `binarySequenceLengthFits`, `binaryPayloadRangeFits`, `scanBinaryObjectSequence`, `decodeBinaryObjectSequence`.

Consolidated tests in `lexer/lexer_test.go`:
- `TestLexBinaryTokenPrimitives`, `TestLexBinaryIntegerSignedBoundaries`, `TestLexBinaryFixedPointRepresentationBoundaries`, `TestLexStandaloneBinaryRealIEEE754Boundaries`.
- `TestLexHomogeneousNumberArrayRepresentationBoundaries`, `TestLexHomogeneousNumberArrayAssignedRepresentationsExhaustive`, `TestLexHomogeneousNumberArrayRejectsReservedRepresentations`, `TestLexHomogeneousNumberArrayCountBoundaries`, `TestLexHomogeneousNumberArrayPayloadTruncationCursor`.
- `TestLexReservedAndUnassignedBinaryTokenErrors`, `TestLexBinaryTokensResolvePLRMSystemNames`, `TestBinaryTokenSystemNameResolutionAndOpaqueLineAccounting`.
- `TestLexBinaryTokenErrorsLeaveDeterministicNextState`, `TestLexBinaryTokensRejectEveryProperPrefix`, `TestLexBinaryTokenTruncationAndStreamContinuity`, `FuzzLexerBinaryTokenTruncationAndBounds`.

No additional test file was created. The existing Lexer suite already centralizes the relevant coverage.

## CI dependency

- CI #3543 / run ID `50597762032` targets source SHA `1220ac69365a8f04fcf4ab7a7a3812375525c910`.
- Latest observed run status: `pending`; `test` job: `queued`.
- This audit does not claim tests passed. Recheck the run before closing the validation item.
- Documentation-only commits do not trigger Go-source path filters.

## Guardrails

- Work directly on `main`.
- Keep Lexer tests in `lexer/lexer_test.go`.
- Preserve all 100% statement-coverage gates.
- Do not change well-covered binary semantics without a reproduced defect or specification gap.

## Incremental audit archive

- The scalar binary token and homogeneous numeric array audit is complete; all identified cases are represented in the consolidated Lexer test suite.
- No production code or test changes were justified by this audit.
- CI #3543 latest observed state: run `pending`, conclusion `null`, job `queued`. Validation remains open.
