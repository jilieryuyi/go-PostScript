# Increment 1522 — Representative PostScript/EPS source corpus smoke test

## Objective

Add one compact, original, representative PostScript/EPS source program to the public `ParseSource` integration suite. The goal is to validate the front end against a realistic combination of Document Structuring Conventions (DSC) comments and common PostScript source constructs, rather than adding another narrow token-only matrix.

This is a parser integration smoke test, not a claim of complete PLRM or DSC conformance and not a substitute for validation against a licensed real-world PS/EPS corpus.

## Scope

- Use an original, small inline source sample; do not copy a copyrighted third-party document.
- Include an EPS header and DSC metadata comments, executable and literal names, procedure definitions, nested arrays and dictionaries, integer/real operands, escaped literal strings, and representative graphics/text operators.
- Parse only through the public `ParseSource` API.
- Assert AST root structure and selected nested token kinds/values/executable attributes.
- Assert selected token source slices and byte-offset/line/column positions, including CRLF handling.
- Reuse the existing `parser/parser_test.go`; do not create a separate Parser test file.
- Add the sample as a seed to the existing public ParseSource parity fuzz target only if the current seed organization supports it without introducing duplication.

## Acceptance checklist

- [x] Archive this plan before source implementation.
- [x] Confirmed the sample is a valid structural PostScript/EPS source: DSC records are comments and the executable source contains procedure/dictionary definitions and graphics operators.
- [ ] Add the representative source integration regression in the existing Parser test file.
- [x] Asserted eight AST roots, procedure/dictionary structure, escaped string decoding, numeric values, literal/executable attributes, exact source slices, and CRLF-aware positions.
- [ ] Keep all Parser tests grouped in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, `go test ./...`, 100% Lexer/Parser statement coverage gates, Race, all three configured Fuzz targets, `go vet ./...`, and diagnostics upload through hosted CI on the exact final source SHA `a3f9255affc284ba8ae0ec06f129f83cf6a397a4`.

## Dependencies and workflow

- Increment 1521 is accepted after CI #3818 passed all gates on source SHA `0533c69383ff72ebd4f0a3dbca29e6904ba62789`.
- Keep each increment's plan and completion status in `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
- CI #3819 on the initial source commit failed the formatting check due to one extra blank line; removed in follow-up source commit `a3f9255affc284ba8ae0ec06f129f83cf6a397a4`. CI #3820 is the replacement run; do not mark this increment complete until it passes on the exact source SHA.
- If the audit shows that the sample duplicates existing coverage without adding useful integration evidence, record that finding and close the increment without a speculative test.
