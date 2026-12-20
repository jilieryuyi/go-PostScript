# Increment 1456 — PostScript whitespace and comment trivia in nested source integration

Date: 2026-12-20
Branch: `main`
Prerequisite: Increment 1455 passed hosted CI #3657.

## Goal
Validate the Lexer → Parser public-source integration across the complete PostScript whitespace byte set and the three conventional line-ending forms. The test should demonstrate that trivia bytes/comments separate adjacent encoded operands without becoming AST nodes or corrupting exact source spans.

## Audit
- [x] Lexer unit tests already enumerate legal PostScript whitespace bytes and reject vertical tab as whitespace.
- [x] Lexer tests cover comments, CR/LF/CRLF, mixed line endings, and deterministic positions.
- [x] Parser tests cover CRLF/comment trivia and encoded strings, but no single public ParseSource case combines the full legal whitespace byte set with mixed line endings and nested encoded strings.
- [x] Archived this incremental plan before source changes.

## Planned work
- [ ] Add one focused public `ParseSource` test built from bytes, using NUL, HT, LF, FF, CR, and SPACE as separators, plus CR/LF/CRLF comments.
- [ ] Place hex and ASCII85 strings in nested array/procedure/dictionary composites; assert trivia is not represented as AST nodes.
- [ ] Assert decoded values and exact token source slices/byte offsets for the encoded operands after mixed whitespace and line endings.
- [ ] Add the byte-oriented sample to the existing `FuzzParseSourcePublicAPIParity` corpus.
- [ ] Keep tests in `parser/parser_test.go`; do not create another test file.
- [ ] Run hosted CI; repair formatting, test, coverage, Race, Fuzz, and Vet failures.
- [ ] Update syntax support and cumulative plan/status/log; close only after every hosted gate passes.

## Constraints
- Work directly on `main`.
- No production changes unless a reproducible defect is found.
- Preserve Lexer and Parser 100% Go statement coverage.
- Keep related tests grouped together.
- This integration milestone is not a claim of complete PLRM conformance.

## Acceptance
- All legal PostScript whitespace bytes act as separators in public-source parsing.
- CR, LF, and CRLF comments do not alter AST structure or encoded-string payloads.
- Encoded token text and source offsets remain exact after mixed trivia.
- Hosted CI passes every configured gate.
