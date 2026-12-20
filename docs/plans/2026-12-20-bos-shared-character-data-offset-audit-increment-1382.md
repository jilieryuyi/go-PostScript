# Increment 1382 — BOS shared character-data offset and materialization audit

Date: 2026-12-20
Branch: `main`
Scope: PLRM Third Edition §3.14.2 name/string object payload offsets and parser materialization.

## Audit questions

1. Are offsets byte-based, range-checked without integer overflow, and allowed to be unaligned where the format permits?
2. Can multiple Type 3 / Type 5 / Type 6 records share identical, contained, overlapping, or adjacent character-data ranges?
3. Is the earliest character-data offset used independent of record traversal order to delimit the fixed-width object-record region?
4. Are shared payloads preserved as values while Parser validates UTF-8 byte lengths and materializes name/string token kinds and attributes?
5. Are all four BOS byte-order / real-format token encodings covered by the same regression matrix?

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1382.1 | Inspect decoder offset/range and record-region boundary logic | [x] Complete — `binaryPayloadRangeFits`, minimum-offset tracking and record-region validation inspected |
| 1382.2 | Map existing lexer tests for shared/overlapping/contained/adjacent/cross-type data offsets | [x] Complete — consolidated tests cover the four BOS encodings |
| 1382.3 | Map Parser tests for UTF-8 byte lengths, Type 3/6 attributes and empty/resolved names | [x] Complete — existing parser tests cover these boundaries |
| 1382.4 | Add or change code only if a concrete uncovered defect is established | [ ] Pending |
| 1382.5 | Record audit result and CI state in cumulative docs | [ ] Pending |

## Guardrails

- Work directly on `main`; no feature branch.
- Keep lexer regressions in `lexer/lexer_test.go` and parser regressions in `parser/parser_test.go`.
- Avoid duplicating existing exhaustive tests or changing production code without a demonstrated defect.
- CI #3541 targets source SHA `3c271215d7bac0bf541776b97cf66fdc3c9ca315`; it was queued at the start of this increment. Record actual runner/step results only.
