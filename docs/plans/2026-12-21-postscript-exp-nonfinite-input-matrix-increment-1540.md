# Increment 1540 — PostScript exp non-finite input matrix

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Domain: LanguageLevel 1 arithmetic / `exp`
- Normative reference: Adobe *PostScript Language Reference*, Third Edition, `exp` operator entry: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=551

## Scope
- Add NaN base, NaN exponent, and negative-infinite exponent cases to the existing invalid-input atomicity matrix.
- Verify each rejected operation preserves both operands and stack depth.
- Reuse `vm/vm_test.go`; no new test file.
- No production change unless the tests reveal a defect.

## Acceptance
- [x] Plan recorded.
- [x] Three non-finite input cases added.
- [x] Existing assertions verify atomic stack preservation.
- [ ] Hosted CI acceptance.
