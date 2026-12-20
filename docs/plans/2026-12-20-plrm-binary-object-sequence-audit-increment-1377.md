# Increment 1377 — PLRM Binary Object Sequence conformance audit

Date: 2026-12-20
Branch: `main`
Prerequisite: Increment 1374 source commit `a76429f` is still awaiting hosted CI #3539. Documentation-only work does not alter the validated source tree or cancel that run.

## Objective

Audit the Binary Object Sequence (BOS) scanner and decoder against Adobe *PostScript Language Reference*, Third Edition, §3.14.2–§3.14.4, especially Figure 3.3, Table 3.27, and encoded system-name semantics.

Primary reference: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf (printed pages 164–171).

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1377.1 | Map BOS framing, normal/extended headers, token byte order, record layout and top-level tag to code/tests | [ ] Pending |
| 1377.2 | Audit every Table 3.27 object type and reserved/unused field rule | [ ] Pending |
| 1377.3 | Audit string/name offsets, array alignment/ranges, empty composite values and shared/cyclic references | [ ] Pending |
| 1377.4 | Audit system-name indices and immediately evaluated-name attribute semantics | [ ] Pending |
| 1377.5 | Audit IEEE/native real and fixed-point representation boundaries across all four BOS token types | [ ] Pending |
| 1377.6 | Add only confirmed conformance regressions to existing `lexer/lexer_test.go`; do not add feature-specific test files | [ ] Pending |
| 1377.7 | Run targeted tests and complete CI on final source commit; inspect all test, formatting, coverage, Race, Fuzz and Vet results | [ ] Pending |
| 1377.8 | Update `docs/SYNTAX_SUPPORT.md`, cumulative plan/status/log with spec references and test evidence | [ ] Pending |

## Confirmed normative checkpoints

- BOS token types 128–131 select big/little byte order and IEEE/native real representation.
- Normal header carries at most 255 top-level objects and 65,535 total bytes; extended header carries wider fields.
- The record area is a continuous sequence of 8-byte objects and ends at the earliest referenced string/name data or token end.
- The first object’s second byte carries the BOS tag; subsidiary record second bytes must be zero.
- Table 3.27 defines object type codes 0, 1, 2, 3, 4, 5, 6, 9 and 10; undefined codes and malformed reserved fields must be rejected.
- String and array offsets are relative to the first top-level object record. Array offsets must be 8-byte aligned and point into object records; string offsets point into character data. Zero-length string/array value offsets are disregarded.
- Multiple references and recursive/self-referential arrays are not prohibited by the encoding.
- System-name substitution occurs at scan time. For immediately evaluated names, the name lookup is performed and the encoded object's literal/executable bit is disregarded for the resulting object.

## Guardrails

- Work directly on `main`; no feature branches.
- Preserve the user's test-file grouping preference: BOS tests stay in `lexer/lexer_test.go`.
- Do not infer complete conformance from statement coverage or source inspection alone.
- No speculative source changes. Every code change requires a precise PLRM rule and a regression that fails before the fix.
- Do not push Go source while #3539 remains queued; this workflow uses cancel-in-progress concurrency.
