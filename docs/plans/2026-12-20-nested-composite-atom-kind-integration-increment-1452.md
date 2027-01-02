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

## Implementation progress
- [x] Added `TestParseNestedCompositeAtomKindsPreserveExecutionAndSourceSpans` to the existing `parser/parser_test.go`.
- [x] Covered integer, real, boolean, null, mark, executable name, literal name, immediately-evaluated name, literal string, hexadecimal string, nested procedure, and nested dictionary/array values through public `ParseSource`.
- [x] Asserted AST shape, decoded values, name execution flags, and exact source slices for atom tokens.
- [x] Added the same valid nested all-atom source as a seed to existing `FuzzParseSourcePublicAPIParity`.
- [x] No production changes and no new test files.
- Source commit: `1b599c221587ea7556323eb1905f2ff19d7adaba`.
- [ ] Hosted CI validation pending.

## CI formatting correction
- [x] CI #3648 identified a gofmt failure before tests ran; the source edit had one extra blank line before the appended test declaration.
- [x] Removed the extra blank line in source commit `41e5168fdcdc0e1f083073d0c41ea607a270a2e9`.
- [ ] Validate the formatting-fix commit through every hosted CI gate.

## CI semantic and formatting correction
- [x] CI #3649 confirmed the remaining gofmt difference was one extra blank line at end of `parser/parser_test.go`; removed it.
- [x] Parser coverage execution also exposed an incorrect test assumption: ASCII `null` and `mark` scan as executable Name tokens (their words are not dedicated ASCII token kinds). Updated expected kind/value/executable metadata accordingly.
- [x] Both corrections committed to `main` in `d01f8ee2e917034b303c6abb4a3f7d8ca939c581`.
- [ ] Hosted CI validation pending.

## Final validation closure
- [x] CI #3650 (run `50639089973`) passed on final source SHA `d01f8ee2e917034b303c6abb4a3f7d8ca939c581`.
- [x] gofmt, `go test ./...`, Lexer/Parser 100.0% statement coverage and gate, Race, Lexer Fuzz, Parser Source Fuzz, arbitrary-token-stream Fuzz, Vet, diagnostics upload, and job completion all passed.
- [x] Increment 1452 is closed.
- CI run: https://github.com/jilieryuyi/go-PostScript/actions/runs/50639089973
