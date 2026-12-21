# Increment 1542 — PostScript rounding signed-zero inputs

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Domain: LanguageLevel 1 arithmetic / `ceiling`, `floor`, `round`, `truncate`
- Normative reference: Adobe *PostScript Language Reference*, Third Edition: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf

## Scope
- Exercise positive and negative zero as real inputs to all four rounding operators.
- Assert output type and sign bit, not only numeric equality.
- Verify one operand remains on stack after success.
- Reuse existing `vm/vm_test.go`; no new test file or production change unless a defect is exposed.

## Acceptance
- [x] Plan recorded.
- [x] Eight signed-zero input cases added.
- [x] Type, sign bit, and stack depth asserted.
- [ ] Hosted CI acceptance.
