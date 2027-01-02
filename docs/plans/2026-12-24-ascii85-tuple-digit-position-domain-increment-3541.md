# Increment 3541 — ASCII85 tuple digit-position and overflow-domain audit

## Goal
Close the remaining narrow ASCII85 tuple evidence gap by exercising every legal digit value in every position of a complete five-digit tuple, including the exact uint32 overflow boundary.

## Scope
- Add TestLexASCII85TupleDigitPositionDomainExhaustive to the existing lexer/lexer_test.go.
- Exercise all 85 ASCII85 digit values in each of the five tuple positions (425 cases).
- Verify exact decoded big-endian uint32 bytes for all in-range one-nonzero-digit tuples.
- Verify that leading digit values 83 and 84 exceed the uint32 range and produce a positioned lexical error.
- Verify token source spelling, token span/cursor, and following ASCII integer continuity for valid tuples; verify cursor position after the closing delimiter for overflow errors.
- No production change and no new test file unless a concrete normative defect is established.

## Acceptance
- [x] All 425 position/value combinations represented in the consolidated Lexer test.
- [x] Expected numeric weight uses the exact base-85 positional coefficient.
- [x] Overflow cases distinguish the highest valid leading digit (82) from invalid leading digits (83 and 84).
- [ ] User-reported local full-suite validation.
- [ ] Update ASCII85 requirement evidence after validation.
- [ ] Overall LanguageLevel 3 conformance remains open pending broader parser, corpus, and normative audits.

## Constraints
Work directly on main; consolidate Lexer tests; do not run or rely on GitHub CI.
