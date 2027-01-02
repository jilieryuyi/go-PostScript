# Increment 1528 — Public-domain PostScript mixed ASCII/binary integration

## Objective

Extend the public-domain `doretree.ps` real-world corpus test with a mixed-encoding variant. Replace two unique ASCII integer operands in the original source with equivalent PLRM type-136 signed 8-bit binary integer tokens. This preserves the original document structure and source byte length while exercising actual ASCII/binary interleaving in a substantial real-world program.

## Source and transformation

- Base fixture: `testdata/postscript/doretree.ps`, public domain by the author's embedded 2000-02-23 dedication and provenance recorded in `testdata/postscript/README.md`.
- Target unique source sequence: `0.2 20 20 592 592 BDR`.
- Replace only the two ASCII `20` spellings with equivalent two-byte type-136 tokens `[0x88, 0x14]` (signed 8-bit integer 20), retaining surrounding whitespace and all other source bytes.
- Build the mixed variant in memory in the test; do not duplicate the 137 KB fixture or modify the original corpus.

## Scope

- Parse both original and mixed source through public `ParseSource`.
- Assert the target sequence occurs exactly once and both replacements preserve total byte length.
- Compare the complete AST recursively: node kind, token kind/value, executable attribute, child order, and source start/end positions.
- Assert each binary token's source span contains exactly its two raw bytes and decodes to integer 20.
- Keep the regression in existing `parser/parser_test.go`; no new test file and no production-code changes unless a specification-backed defect appears.

## Acceptance checklist

- [x] Archive plan before implementation.
- [x] Added `TestParseSourcePublicDomainDoreTreeMixedBinaryTokens`; it derives a mixed source from the original public-domain fixture by replacing two ASCII integer operands with equivalent type-136 binary integer tokens.
- [x] Added recursive AST equivalence checks for node/token kinds, values, execution attributes, child order and source positions; asserted both binary tokens' exact two-byte source spans.
- [x] Kept all Parser tests in parser/parser_test.go; no new test file.
- [ ] CI #3827 must pass all gates on final source SHA `28adea6ad4e7bcd40d19deef042e2987d2318387`.
- [x] CI #3827 completed successfully on exact final source SHA `28adea6ad4e7bcd40d19deef042e2987d2318387`.

## Dependencies and constraints

- Increment 1527 completed after CI #3825 / run 50681869574 passed on source SHA `ad214dc1380677ecbf1715a0ae7b178eadab6ad0`.
- The binary token encoding is PLRM §3.14.1; type 136 is a signed 8-bit integer whose payload byte is interpreted as signed.
- Preserve the source fixture and its public-domain provenance. Do not infer license rights for other Ghostscript examples.
- Continue on `main`; keep Parser tests consolidated.


## Final acceptance — CI #3827
- [x] Exact source SHA: `28adea6ad4e7bcd40d19deef042e2987d2318387`.
- [x] CI run `50682407384` / #3827 completed `success`; all 17 configured steps succeeded.
- [x] gofmt, full `go test ./...`, Lexer/Parser 100.0% statement-coverage gates, coverage uploads, Race, Lexer Grammar Fuzz, Parser Source Fuzz, Parser Arbitrary Token Streams Fuzz, Vet, and diagnostics uploads all passed.
- [x] The real public-domain Dore Tree document parsed successfully both as ASCII and with two equivalent binary integer tokens interleaved; complete AST structure and source positions matched.
- [x] Increment 1528 is COMPLETED.
