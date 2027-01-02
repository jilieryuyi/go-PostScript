# Increment 1381 — BOS signed name-length lower-bound regression

Date: 2026-12-20
Branch: `main`
Normative reference: Adobe *PostScript Language Reference*, Third Edition, §3.14.2, p. 167.

## Finding

PLRM specifies that the BOS name-object length field is a signed 16-bit integer: positive values are inline-name lengths, zero is reserved, and -1 is the system-name sentinel. The decoder correctly interprets it through `int16(obj.Length)`. Existing malformed-name coverage tests `0xfffe` (-2), but does not pin the lower signed boundary `0x8000` (-32768). Add that boundary case to the existing lexer test table; keep tests in `lexer/lexer_test.go`.

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1381.1 | Confirm signed name-length semantics from PLRM and inspect decoder | [x] Complete — PLRM §3.14.2 says 16-bit signed; decoder switches on `int16(obj.Length)` |
| 1381.2 | Identify consolidated malformed-name test | [x] Complete — `TestDecodeBinaryObjectSequenceRejectsInvalidSystemNameReferences` |
| 1381.3 | Add `0x8000` lower-bound malformed-length case to existing test table | [x] Complete — added to existing lexer test table in commit `3c27121` |
| 1381.4 | Run lexer/parser tests and complete CI for exact source SHA; record executed gates only | [ ] Pending |
| 1381.5 | Update cumulative plan/status/log/syntax support and archive result | [x] Complete — all cumulative documents updated |

## Guardrails

- Commit directly to `main`; do not create a feature branch.
- No new test file; no production change unless the new case exposes a real defect.
- CI #3540 remains queued for older source SHA `858443f`; monitor it and validate the newest source commit separately.
- No claim of test success until a runner executes and completes the relevant steps.


## Implementation and validation record

- Source test commit: `3c271215d7bac0bf541776b97cf66fdc3c9ca315`.
- Added the `0x8000` (-32768) lower signed-boundary case to the existing `TestDecodeBinaryObjectSequenceRejectsInvalidSystemNameReferences` table in `lexer/lexer_test.go`.
- No production change and no new test file; the decoder already rejects this reserved negative value correctly.
- CI #3541 (`50596740286`) targets this exact source SHA and is queued. No local Go test run was possible in the current environment; do not claim tests passed until CI executes.
