# Increment 3540 — ASCII85 payload byte-domain audit

## Goal
Exercise every possible source byte inside PostScript ASCII85 encoded data and verify the distinction between ignored whitespace, alphabet digits, zero shorthand and invalid bytes.

## Scope
- Sweep all byte values 0x00–0xff in an ASCII85 payload position.
- Verify all six PostScript scanner whitespace bytes are ignored.
- Verify every ordinary ASCII85 digit ! through u decodes in a bounded tuple; test z separately at a tuple boundary.
- Reject all bytes outside the ASCII85 alphabet and legal shorthand.
- Check decoded bytes, raw token text, source span/cursor, following ASCII token and EOF.
- Keep tests in `lexer/lexer_test.go`; no production change unless a normative defect is demonstrated.

## Acceptance
- [ ] All 256 payload byte values covered.
- [ ] Exact decoded output and invalid-byte diagnostics checked.
- [ ] Source token boundary and following-token continuity checked.
- [ ] User-reported local full-suite validation recorded; no duplicate test execution.
- [ ] Overall LanguageLevel 3 conformance remains open pending broader syntax, parser, corpus and normative audits.

## Constraints
Work directly on `main`; consolidate Lexer tests; ignore GitHub CI.
