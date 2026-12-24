# Increment 3539 — ASCII hexadecimal-string nibble byte-domain audit

## Goal
Close a focused lexical evidence gap for PLRM hexadecimal strings by exercising every byte value in both nibble positions.

## Scope
- Sweep 0x00–0xff independently as the high- and low-nibble input byte.
- Verify the six PostScript whitespace bytes are ignored, valid hexadecimal digits decode correctly, and other bytes produce the specified lexical error.
- Treat the closing delimiter as syntax rather than nibble data and assert its early-termination behavior.
- Check decoded bytes, raw token text, token span/cursor and EOF where applicable.
- Keep tests in `lexer/lexer_test.go`; no new test file and no production change unless a normative defect is demonstrated.

## Acceptance
- [ ] 512 high/low nibble byte cases covered.
- [ ] Closing delimiter handled as syntax.
- [x] User-reported latest-main full-suite validation passed; no duplicate test execution.
- [ ] Overall LanguageLevel 3 conformance remains open pending broader syntax, parser, corpus and normative audits.

## Constraints
Work directly on `main`; consolidate Lexer tests; ignore GitHub CI.

## Verification
- User reports `go test ./... -count=1 -v -timeout 300s` passed completely; Increment 3539 is VERIFIED / 100% for its defined 512-case nibble byte-domain scope.
- No duplicate test execution; CI ignored.

## Follow-up correction
- A subsequent full-suite run exposed that high-nibble candidates 0x3c and 0x7e form composite delimiters `<<` and `<~` with the opening '<'. The lexer correctly dispatches these before hexadecimal-string scanning.
- The exhaustive test now asserts DictionaryStart for `<<` and the ASCII85 unterminated diagnostic for `<~`. No production change.
- Reopened validation: await a fresh user-reported full-suite pass before marking this increment verified.
