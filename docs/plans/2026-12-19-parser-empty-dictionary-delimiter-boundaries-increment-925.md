# Increment 925 — empty Dictionary delimiter and following-root boundaries

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Strengthen the parser boundary coverage for empty literal dictionaries when trivia occurs between delimiters. Verify the closing delimiter is consumed exactly once, subsequent top-level objects remain separate, and AST token source spans remain faithful.

## Design
- Add one table-driven test to existing parser/parser_test.go.
- Cover adjacent delimiters, comment plus LF between delimiters, and CRLF-separated delimiters with a preceding and following top-level atom.
- Tokenize each source with lexer.New(...).All(), parse with ParseSource, and compare dictionary opening-token spans to lexer tokens.
- Assert dictionary is literal and empty, root ordering/value preservation, and EOF cursor behavior where directly observable via Parser.

## Acceptance
- [x] Archived plan before implementation.
- [x] Test remains in existing `parser/parser_test.go`.
- [x] Covered adjacent `<<>>` delimiters.
- [x] Covered comment/LF and CRLF trivia between delimiters.
- [x] Asserted empty literal DictionaryNode, exact opening-token span, root ordering, preceding/following integer atoms, and final parser cursor/depth.
- [x] No production changes and no additional test file.
- [x] Go CI run #2817 and Runner Diagnostic #2431 were created for test commit `3b5e45b97bce2b9d4ab7bcdf87fb28215cf30b27`; both jobs completed with `failure`, but `steps=null` and `logs_url=null`, so the root cause is unknown. CI failure did not block development.
- [ ] Local gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted; no passing-test or coverage claim is made.

## Validation
- Run gofmt, focused Parser tests, go test ./..., race, vet, and coverage when a Go runtime is available.
- Otherwise record checks as unexecuted; do not claim passing tests or coverage.
