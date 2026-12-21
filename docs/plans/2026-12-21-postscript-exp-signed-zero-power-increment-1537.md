# Increment 1537 — PostScript exp signed-zero power cases

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Domain: LanguageLevel 1 arithmetic / `exp`
- Normative reference: Adobe *PostScript Language Reference*, Third Edition, `exp` operator entry: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=551

## Scope

1. Add signed-zero base cases for odd and even positive integer exponents.
2. Include positive zero base with a positive exponent.
3. Explicitly assert preservation of negative zero for the odd-power case.
4. Keep all tests in existing `vm/vm_test.go`.
5. Do not change production code unless conformance testing reveals a mismatch.

## Acceptance

- [x] Plan recorded.
- [x] Three signed-zero exponent cases added to existing binary numeric operator table.
- [x] Negative-zero sign explicitly asserted.
- [ ] Hosted CI passes on final source SHA.
