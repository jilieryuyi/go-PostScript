# Increment 1515 — PostScript lexical grammar completeness audit

## Goal
Continue toward complete PostScript language parsing by auditing the Lexer token grammar against the language's lexical forms and the repository's existing regression coverage. Statement coverage alone is not treated as proof of grammar completeness.

## Audit scope
- Scanner dispatch and token boundaries: whitespace, comments, delimiters, names, literal names, immediately evaluated names, numbers, booleans, null-like atoms.
- Literal strings: nested parentheses, escape sequences, octal escapes, line continuations, CR/LF normalization, raw token text and source spans.
- Hex strings and ASCII85 strings: whitespace, terminators, malformed payloads, token adjacency, source positions.
- Binary Object Sequence entry points and their interaction with surrounding ASCII tokens.
- Public ParseSource AST shape and source-span preservation for representative token classes.

## Existing baseline
- [x] Parser tests already cover nested composites, mismatched/unterminated delimiters, EOF framing, numeric/radix matrices, literal-string escape matrices, ASCII85 integration, names, and BOS.
- [x] Lexer tests already cover string escapes, octal boundaries, hex/ASCII85 forms, whitespace/comment termination, delimiter boundaries, numeric parsing, and BOS.
- [ ] Complete a focused gap matrix by mapping each lexical production to at least one positive, negative, and boundary test; do not duplicate existing cases.
- [ ] Add only confirmed missing cases to existing lexer/lexer_test.go or parser/parser_test.go.
- [ ] Fix any reproducible scanner/parser behavior defect found by the audit.

## Constraints
- Keep tests grouped in existing module test files; no new test files for isolated cases.
- Prefer table-driven coverage where cases share semantics.
- Do not alter runtime/operator semantics as part of a lexical-parser increment.
- No production change without a reproducible defect and a regression test.

## Acceptance criteria
- [ ] Lexical production-to-test gap matrix reviewed and archived.
- [ ] gofmt and go test ./... pass.
- [ ] Lexer and Parser statement coverage each remain 100%.
- [ ] go test -race ./..., all three configured fuzz targets, and go vet ./... pass.
- [ ] Hosted CI passes on the exact final source SHA.

## Baseline
- Increment 1514 completed with CI #3804 / run 50676199042 passing all workflow steps on source SHA 24146d9b7e05fab3a9b685c6b9e67309886ca9ab.
- Main branch remains the development target.

## Status
PLANNED — audit plan archived before further implementation.
