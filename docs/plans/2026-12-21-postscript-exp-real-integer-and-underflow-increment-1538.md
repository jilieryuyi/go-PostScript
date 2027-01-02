# Increment 1538 — PostScript exp integer-valued real exponents and underflow

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Domain: LanguageLevel 1 arithmetic / `exp`
- Normative reference: Adobe *PostScript Language Reference*, Third Edition, `exp` operator entry: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf#page=551

## Scope

1. Verify a negative base raised to an even integer-valued real exponent.
2. Verify a negative base raised to an odd integer-valued real exponent.
3. Verify positive finite underflow to zero is accepted as a finite result rather than treated as overflow/domain failure.
4. Reuse existing `vm/vm_test.go` binary numeric operator tables and assertions.
5. No production change unless tests demonstrate a standards mismatch.

## Acceptance

- [x] Plan recorded.
- [x] Three cases added to existing VM operator test table.
- [x] Existing assertions check real result and stack consumption.
- [ ] Hosted CI pass on final SHA.
