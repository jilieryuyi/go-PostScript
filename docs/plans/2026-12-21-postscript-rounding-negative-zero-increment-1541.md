# Increment 1541 — PostScript rounding negative-zero preservation

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Domain: LanguageLevel 1 arithmetic / `ceiling`, `round`, `truncate`
- Normative reference: Adobe *PostScript Language Reference*, Third Edition, arithmetic operator entries: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf

## Scope
- Test negative fractional inputs that round toward zero for `ceiling`, `round`, and `truncate`.
- Assert the real result is negative zero, not merely numerically equal to zero.
- Reuse existing `vm/vm_test.go`; no new test file.
- No production change unless the regression test exposes a defect.

## Acceptance
- [x] Plan recorded.
- [x] Signed-zero assertions added for three rounding operators.
- [x] Result type and stack depth asserted.
- [ ] Hosted CI acceptance.
