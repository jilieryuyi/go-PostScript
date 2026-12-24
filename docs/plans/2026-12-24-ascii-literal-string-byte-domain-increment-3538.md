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
- [ ] Existing local full-suite test feedback is recorded; no duplicate execution.
- [ ] No CI results are used.
- [ ] Overall LanguageLevel 3 conformance remains open pending remaining syntax, parser, corpus and normative audits.

## Constraints
Work directly on `main`; consolidate Lexer tests in `lexer/lexer_test.go`; avoid redundant tests and files.
