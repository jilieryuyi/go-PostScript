# Increment 1536 — PostScript atan signed-zero and axis matrix

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Domain: LanguageLevel 1 arithmetic / `atan`
- Normative reference: Adobe *PostScript Language Reference*, Third Edition, `atan` operator entry: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=549

## Scope

1. Complete the four cardinal-axis checks, including the positive horizontal axis.
2. Exercise positive and negative real zero as the numerator with a positive denominator.
3. Exercise negative real zero as the denominator for positive and negative numerators.
4. Preserve the existing four-quadrant tests and exact degree/range assertions.
5. Keep all cases in existing `vm/vm_test.go`; no new test file.
6. Change production code only if the matrix reveals a mismatch.

## Acceptance criteria

- [x] Record the increment plan before implementation.
- [x] Add five signed-zero / axis cases to the existing binary numeric operator table.
- [x] Reuse the existing assertion for real result type, degree value, and complete operand consumption.
- [ ] Hosted CI formatting, full tests, Lexer/Parser 100% statement coverage, Race, three Fuzz targets, and Vet pass on the final source SHA.
- [ ] Record final main SHA and hosted CI result.

## Implementation checkpoint — 2026-12-21

- Existing `atan` uses `math.Atan2(num, den)`, converts radians to degrees, and adjusts negative angles into the PostScript nonnegative range.
- Added positive horizontal axis and signed-zero numerator/denominator cases; the established table checks the result type and stack shape.
- No production change was needed based on the current matrix.
