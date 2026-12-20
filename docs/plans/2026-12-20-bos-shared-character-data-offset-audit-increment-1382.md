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
| 1382.4 | Add or change code only if a concrete uncovered defect is established | [x] Complete — no uncovered defect established; avoided redundant tests and speculative changes |
| 1382.5 | Record audit result and CI state in cumulative docs | [x] Complete — cumulative docs updated |

## Guardrails

- Work directly on `main`; no feature branch.
- Keep lexer regressions in `lexer/lexer_test.go` and parser regressions in `parser/parser_test.go`.
- Avoid duplicating existing exhaustive tests or changing production code without a demonstrated defect.
- CI #3541 targets source SHA `3c271215d7bac0bf541776b97cf66fdc3c9ca315`; it was queued at the start of this increment. Record actual runner/step results only.

## Audit result

- Decoder uses a subtraction-based unsigned range guard (`binaryPayloadRangeFits`) and tracks the minimum non-empty character-data offset independent of object traversal order. The record region is then checked for alignment, exact record count, and array-reference containment.
- Existing lexer coverage includes shared identical ranges, contained ranges, partial overlaps, adjacent intervals, cross-type Name/String reuse, Type 3/Type 6 shared name text, reverse-ordered offsets, unaligned offsets, empty-string ignored offsets, and exact end boundaries.
- These shared/overlap cases are exercised for all four BOS token encodings (128–131).
- Parser coverage checks UTF-8 byte lengths (not rune counts), empty/resolved/unresolved names, Type 3 executable/literal attributes, and Type 6 immediately-evaluated-name semantics.
- No concrete implementation defect or missing regression was found. No source change and no additional test were justified.
- CI #3541 (`50596740286`) still queued on source SHA `3c271215d7bac0bf541776b97cf66fdc3c9ca315`; runner not allocated and no steps executed. The audit/docs commit does not change that source SHA.
