# Increment 3542 — ASCII85 partial-tuple digit-position domain

## Goal
Exhaustively validate the arithmetic and output semantics of incomplete final ASCII85 tuples for every legal digit value at every present digit position.

## Scope
- Add `TestLexASCII85PartialTupleDigitPositionDomainExhaustive` to the existing `lexer/lexer_test.go`.
- Cover final tuple lengths 2, 3, and 4; every present position; all 85 legal ASCII85 digit values (765 cases).
- Independently calculate the five-digit padded tuple by filling absent trailing positions with digit 84 (`u`).
- Assert rejection when the padded tuple exceeds uint32, and otherwise assert exactly `n-1` decoded bytes for an n-digit final tuple.
- Verify token spelling, source span/cursor and following ASCII integer continuity.
- No production change and no new test file unless a concrete normative defect is established.

## Acceptance
- [x] 765 position/value cases added to consolidated Lexer tests.
- [x] Oracle covers ASCII85 trailing-`u` padding and uint32 bound.
- [x] Valid partial tuples assert exact output length and bytes.
- [ ] User-reported local full-suite validation.
- [ ] Reconcile the ASCII85 requirement row after validation.
- [ ] Overall LanguageLevel 3 conformance remains open pending broader lexical/parser, corpus and normative audits.

## Constraints
Work directly on `main`; keep tests grouped in `lexer/lexer_test.go`; do not run or rely on GitHub CI.
