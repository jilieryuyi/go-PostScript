# Increment 3538 — ASCII literal-string byte-domain conformance

## Goal
Extend language-level lexical conformance beyond Binary Tokens by auditing the PostScript parenthesized literal-string byte handling.

## Scope
- Exercise every byte value 0x00–0xff as one logical literal-string character.
- Encode delimiters and escape introducers according to PostScript string syntax; account for CR/LF normalization and escape semantics.
- Assert decoded bytes, original token text, source span, and EOF position.
- Keep the regression in `lexer/lexer_test.go`; do not add a test file or change production code unless a normative defect is demonstrated.
- Update requirements, roadmap, development status and log.

## Acceptance
- [ ] All 256 byte values have explicit expected decoded semantics.
- [ ] Token raw text and source positions are verified.
- [x] User-reported latest-main full-suite test passed; no duplicate execution.
- [ ] No CI results are used.
- [ ] Overall LanguageLevel 3 conformance remains open pending remaining syntax, parser, corpus and normative audits.

## Constraints
Work directly on `main`; consolidate Lexer tests in `lexer/lexer_test.go`; avoid redundant tests and files.

## Implementation update
- [x] Added exhaustive 0x00–0xff byte-value coverage in existing `lexer/lexer_test.go`.
- [x] Encoded literal delimiters and backslash according to PostScript string syntax.
- [x] Asserted CR/LF normalization, decoded payload, raw token text, source span and EOF.
- [x] No production change and no new test file.
- [x] User reports latest-main `go test ./... -count=1 -v -timeout 300s` passed; no duplicate execution.
- **Status: VERIFIED / 100% for this increment's defined scope.**
