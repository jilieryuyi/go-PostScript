# Increment 1535 — PostScript round halfway-neighbor conformance matrix

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Domain: LanguageLevel 1 arithmetic / `round`
- Normative reference: Adobe *PostScript Language Reference*, Third Edition, `round` operator entry (official PDF, printed page 652 / PDF page 666): https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=666

## Scope

1. Lock down the normative tie rule: when equally close to two integers, `round` returns the greater integer (so `2.5 -> 3.0` and `-2.5 -> -2.0`).
2. Test the immediately representable float64 values on both sides of positive and negative half-way boundaries using `math.Nextafter`.
3. Include the negative half boundary around zero to exercise the negative fractional branch.
4. Assert the result remains a PostScript real for real operands and the operand stack retains exactly one result.
5. Keep tests in existing `vm/vm_test.go`; do not create another test file.
6. Change production code only if the expanded matrix demonstrates a mismatch.

## Acceptance criteria

- [x] Recorded the increment plan before implementation.
- [x] Added nine half-way and adjacent-representable-value cases to existing `vm/vm_test.go`.
- [x] Tests assert greater-integer tie behavior and real result type.
- [ ] Hosted CI formatting, full tests, Lexer/Parser 100% statement coverage, Race, three Fuzz targets, and Vet pass on the final source SHA.
- [ ] Record final main SHA and hosted CI result after CI completes.

## Implementation checkpoint — 2026-12-21

- Existing `unaryNumericOperator` already uses `math.Modf` and explicit half-way comparisons, matching the PLRM rule without adding 0.5 (which could misround adjacent representable values).
- Added regression coverage immediately below, exactly at, and immediately above +2.5 and -2.5, plus the -0.5 neighborhood.
- No production change was indicated; tests remain grouped in `vm/vm_test.go`.
- `round` is tracked as `tested`, not `conformant`, until standard error behavior and the remaining operator-level PLRM checklist are audited.
