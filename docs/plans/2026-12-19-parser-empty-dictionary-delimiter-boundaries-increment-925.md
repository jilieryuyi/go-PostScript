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
- [x] Corrected Go string escapes so LF/CRLF fixtures (including Increment 924 trailing-trivia fixtures) contain actual line-ending bytes.
- [x] Go CI #2817 / Runner Diagnostic #2431 for initial test commit `3b5e45b97bce2b9d4ab7bcdf87fb28215cf30b27` and Go CI #2818 / Runner Diagnostic #2432 for corrected test commit `1851303b3664b5aff85507bf30971aa5754f1fc1` all failed with `steps=null` and `logs_url=null`; root cause is unknown. CI failures did not block development.
- [x] Corrected test commit: `1851303b3664b5aff85507bf30971aa5754f1fc1`.
- [ ] Local gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted; no passing-test or coverage claim is made.

## Validation
- Run gofmt, focused Parser tests, go test ./..., race, vet, and coverage when a Go runtime is available.
- Otherwise record checks as unexecuted; do not claim passing tests or coverage.
