# Increment 1452 — Nested composite atom-kind and source-span integration

Date: 2026-12-20
Branch: `main`

## Goal
Strengthen the public Lexer → Parser integration matrix by validating all principal ASCII atom categories together inside nested arrays, procedures, and dictionaries, including execution attributes and exact token source slices.

## Audit findings
- `TestParseAllAtomKinds` validates the atom inventory in a flat top-level stream.
- `TestParseNameExecutionAttributesInNestedContexts` validates executable, literal, and immediately-evaluated names in procedures and dictionaries.
- Representative PostScript snippets validate composite shapes, but there is no single focused nested-source case asserting the full atom inventory, composite nesting, execution flags, and source-span identity together.
- Keep the regression in the existing `parser/parser_test.go`; no additional test file or fixture directory.

## Planned work
- [x] Inspect existing atom-kind, nested-name, and representative source integration tests to avoid duplicating their individual assertions.
- [x] Archive this incremental plan before source changes.
- [ ] Add one public `ParseSource` integration regression containing integer, real, boolean, null, mark, executable name, literal name, immediately-evaluated name, literal string, hex string, nested procedure, and nested dictionary/array operands.
- [ ] Assert AST composite shape, atom token kinds/decoded values, executable flags, and exact source slices for every atom token.
- [ ] Add the authored valid source to the existing `FuzzParseSourcePublicAPIParity` seed corpus if its current seed inventory does not already contain an equivalent nested all-atom program.
- [ ] Run hosted CI on the source commit; repair any concrete failures and repeat all gates.
- [ ] Update syntax matrix and development plan/status/log with final evidence; close only after all CI gates pass.

## Constraints
- Work directly on `main`; no feature branch.
- Group all Parser tests and fuzz seeds in `parser/parser_test.go`.
- No production changes unless the regression exposes a reproducible implementation defect.
- Preserve 100% Lexer/Parser Go statement coverage.
- Do not claim complete PLRM language conformance from this focused integration case.

## Acceptance
- A single nested source program exercises all listed atom kinds through the public API.
- AST kind/value/execution metadata and token source slices are asserted.
- Hosted CI passes gofmt, `go test ./...`, Lexer/Parser 100% statement coverage and gate, Race, all configured Fuzz targets, and Vet.
