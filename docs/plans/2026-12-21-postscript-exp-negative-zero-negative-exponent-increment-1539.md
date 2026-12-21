# Increment 1539 — PostScript exp negative-zero negative-exponent errors

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Domain: LanguageLevel 1 arithmetic / `exp`
- Normative reference: Adobe *PostScript Language Reference*, Third Edition, `exp` operator entry: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=551

## Scope

- Add negative-zero base with negative even and odd exponents to the existing invalid-input atomicity matrix.
- Verify non-finite results are rejected without consuming or changing either operand.
- Keep tests in existing `vm/vm_test.go`; no new test file.
- No production change unless a test exposes a semantic defect.

## Acceptance

- [x] Plan recorded.
- [x] Two negative-zero negative-exponent cases added to existing atomicity test.
- [x] Existing assertions verify both operands and stack depth remain unchanged.
- [ ] Hosted CI acceptance on final main SHA.
